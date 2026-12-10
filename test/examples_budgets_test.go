package test_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/gruntwork-io/terratest/modules/terraform"
	test_structure "github.com/gruntwork-io/terratest/modules/test-structure"
)

// TestBudgets applies examples/budgets once, then proves three things against the live account:
// apply_3 is attached with cloudfront off (#210); the module's character counts match what IAM
// stores; and each size guard passes at its limit and refuses one character under it (#211, #212).
func TestBudgets(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	root := test_structure.CopyTerraformFolderToTemp(t, "../", "examples/budgets")

	opts := &terraform.Options{
		TerraformDir: root,
		Upgrade:      false,
		NoColor:      true,
		Vars:         map[string]interface{}{"namespace": strings.ToLower(random.UniqueID())},
	}
	// Registered before apply so a failure anywhere below still destroys the user and role.
	// Destroy does not evaluate preconditions, so the limits the test breaks cannot block it.
	defer terraform.DestroyContext(t, ctx, opts)
	terraform.InitAndApplyContext(t, ctx, opts)

	chars := readPolicyChars(ctx, t, opts)
	role := terraform.OutputContext(t, ctx, opts, "apply_role_name")

	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion("us-east-1"))
	if err != nil {
		t.Fatal(err)
	}
	client := iam.NewFromConfig(cfg)

	apply3ARN := attachedApply3(ctx, t, client, role)
	assertStoredSizes(ctx, t, client, role, apply3ARN, chars)

	// Trust guard: passes at the limit, refuses one under it, naming the document and the resource.
	nt := chars["apply_trust"]
	opts.Vars["trust_policy_max_chars"] = nt
	if _, err = terraform.InitAndPlanContextE(t, ctx, opts); err != nil {
		t.Fatalf("plan at trust_policy_max_chars=%d (the measured size) failed: %v", nt, err)
	}
	opts.Vars["trust_policy_max_chars"] = nt - 1
	_, err = terraform.InitAndPlanContextE(t, ctx, opts)
	wantRefusal(t, err,
		fmt.Sprintf("apply_trust is %d characters; trust_policy_max_chars is %d.", nt, nt-1),
		`in resource "aws_iam_role" "apply"`)
	delete(opts.Vars, "trust_policy_max_chars")

	// Managed guard: one literal shared by all three apply policies, so the pair runs at the largest.
	maxKey, maxN := largestManaged(chars)
	sizeFile := filepath.Join(root, "..", "..", "policy-size.tf")
	setManagedLimit(t, sizeFile, maxN)
	defer setManagedLimit(t, sizeFile, awsManagedPolicyMaxChars)
	if _, err = terraform.InitAndPlanContextE(t, ctx, opts); err != nil {
		t.Fatalf("plan at managed limit %d (the largest measured, %s) failed: %v", maxN, maxKey, err)
	}
	setManagedLimit(t, sizeFile, maxN-1)
	_, err = terraform.InitAndPlanContextE(t, ctx, opts)
	wantRefusal(t, err,
		fmt.Sprintf("%s is %d characters; the AWS limit is %d.", maxKey, maxN, maxN-1),
		fmt.Sprintf(`in resource "aws_iam_policy" "%s"`, maxKey))
}

// readPolicyChars reads the policy_chars output as ints and fails unless the entries the test uses exist.
func readPolicyChars(ctx context.Context, t *testing.T, opts *terraform.Options) map[string]int {
	t.Helper()
	chars := map[string]int{}
	for k, v := range terraform.OutputMapOfObjectsContext(t, ctx, opts, "policy_chars") {
		// terratest's parseMap turns whole-number floats into int.
		switch n := v.(type) {
		case int:
			chars[k] = n
		case float64:
			chars[k] = int(n)
		default:
			t.Fatalf("policy_chars[%q] = %#v, want a number", k, v)
		}
	}
	for _, k := range []string{"apply_1", "apply_2", "apply_3", "apply_trust"} {
		if _, present := chars[k]; !present {
			t.Fatalf("policy_chars has no %q entry: %v", k, chars)
		}
	}
	return chars
}

// attachedApply3 returns the ARN of <role>-3 and fails unless it is attached to the role (#210:
// cloudfront is off in the example, so before the fix nothing created it).
func attachedApply3(ctx context.Context, t *testing.T, client *iam.Client, role string) string {
	t.Helper()
	attached, err := client.ListAttachedRolePolicies(ctx,
		&iam.ListAttachedRolePoliciesInput{RoleName: aws.String(role)})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range attached.AttachedPolicies {
		if aws.ToString(p.PolicyName) == role+"-3" {
			return aws.ToString(p.PolicyArn)
		}
	}
	t.Fatalf("%s-3 is not attached to %s; backup and cloudwatch grant nothing with cloudfront off", role, role)
	return ""
}

// assertStoredSizes compares the module's measure with what IAM actually stores, read independently.
func assertStoredSizes(
	ctx context.Context, t *testing.T, client *iam.Client, role, apply3ARN string, chars map[string]int,
) {
	t.Helper()
	got, err := client.GetRole(ctx, &iam.GetRoleInput{RoleName: aws.String(role)})
	if err != nil {
		t.Fatal(err)
	}
	if n := minifiedChars(t, aws.ToString(got.Role.AssumeRolePolicyDocument)); n != chars["apply_trust"] {
		t.Errorf("trust policy: IAM stores %d characters, policy_chars says %d", n, chars["apply_trust"])
	}
	pol, err := client.GetPolicy(ctx, &iam.GetPolicyInput{PolicyArn: aws.String(apply3ARN)})
	if err != nil {
		t.Fatal(err)
	}
	ver, err := client.GetPolicyVersion(ctx, &iam.GetPolicyVersionInput{
		PolicyArn: aws.String(apply3ARN),
		VersionId: pol.Policy.DefaultVersionId,
	})
	if err != nil {
		t.Fatal(err)
	}
	if n := minifiedChars(t, aws.ToString(ver.PolicyVersion.Document)); n != chars["apply_3"] {
		t.Errorf("apply_3: IAM stores %d characters, policy_chars says %d", n, chars["apply_3"])
	}
}

// largestManaged returns the apply policy with the most characters: the managed limit is one literal
// shared by all three, so a pass/refuse pair at any smaller one would refuse the largest instead.
func largestManaged(chars map[string]int) (string, int) {
	maxKey, maxN := "", 0
	for _, k := range []string{"apply_1", "apply_2", "apply_3"} {
		if chars[k] > maxN {
			maxKey, maxN = k, chars[k]
		}
	}
	return maxKey, maxN
}

// minifiedChars counts the characters of a URL-encoded policy document with white space removed,
// which is how IAM sizes a policy.
func minifiedChars(t *testing.T, encoded string) int {
	t.Helper()
	doc, err := url.PathUnescape(encoded) // PathUnescape: a literal "+" stays "+"
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err = json.Compact(&buf, []byte(doc)); err != nil {
		t.Fatal(err)
	}
	return utf8.RuneCount(buf.Bytes())
}

var managedLimit = regexp.MustCompile(`managed_policy_max_chars\s*=\s*\d+`)

// setManagedLimit rewrites the one managed-policy literal in the temp copy, and fails unless exactly
// one line matched, so a missed rewrite cannot pass on the real 6144.
func setManagedLimit(t *testing.T, path string, n int) {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if c := len(managedLimit.FindAll(src, -1)); c != 1 {
		t.Fatalf("%s: %d managed_policy_max_chars assignments, want exactly 1", path, c)
	}
	out := managedLimit.ReplaceAll(src, []byte(fmt.Sprintf("managed_policy_max_chars = %d", n)))
	if err = os.WriteFile(path, out, 0o600); err != nil {
		t.Fatal(err)
	}
}

// wantRefusal requires a plan error carrying BOTH the guard's message and the resource it names. A plan
// can fail for many reasons (credentials, region, provider download); only these two together are the guard.
func wantRefusal(t *testing.T, err error, msg, resource string) {
	t.Helper()
	if err == nil {
		t.Fatalf("plan succeeded; want a refusal %q", msg)
	}
	// Terraform wraps diagnostic text at about 78 columns, so compare with white space collapsed.
	got := strings.Join(strings.Fields(err.Error()), " ")
	if !strings.Contains(got, msg) || !strings.Contains(got, resource) {
		t.Fatalf("plan failed, but not with the guard: want %q and %q in:\n%v", msg, resource, err)
	}
}
