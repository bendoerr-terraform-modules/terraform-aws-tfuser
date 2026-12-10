package test_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/gruntwork-io/terratest/modules/terraform"
	test_structure "github.com/gruntwork-io/terratest/modules/test-structure"
)

// awsManagedPolicyMaxChars is IAM's customer managed policy quota, and the module's literal.
const awsManagedPolicyMaxChars = 6144

// planOnly copies the root to a temp dir and returns options for the plan_only fixture.
func planOnly(t *testing.T, vars map[string]interface{}) *terraform.Options {
	t.Helper()
	return planFixture(t, "test/fixtures/plan_only", vars)
}

// planFixture copies the root to a temp dir and returns plan options for the named fixture.
func planFixture(t *testing.T, fixture string, vars map[string]interface{}) *terraform.Options {
	t.Helper()
	dir := test_structure.CopyTerraformFolderToTemp(t, "../", fixture)
	all := map[string]interface{}{"namespace": strings.ToLower(random.UniqueID())}
	for k, v := range vars {
		all[k] = v
	}
	// InitAndPlanAndShow* refuses without a plan file (terratest v1.0.1 plan.go:62). dir is a per-call
	// temp copy, so parallel tests never share it.
	return &terraform.Options{
		TerraformDir: dir,
		PlanFilePath: filepath.Join(dir, "tfplan"),
		Upgrade:      false,
		NoColor:      true,
		Vars:         all,
	}
}

// apply_3 holds the backup, cloudfront and cloudwatch statements, so it must exist when
// any of them is set (#210: it used to follow cloudfront alone).
func TestApply3GateFollowsItsFlags(t *testing.T) {
	t.Parallel()
	policy := "module.tfuser.aws_iam_policy.apply_3[0]"
	attach := "module.tfuser.aws_iam_role_policy_attachment.apply_3[0]"

	cases := []struct {
		name string
		vars map[string]interface{}
		want bool
	}{
		{"backup", map[string]interface{}{"backup": true}, true},
		{"cloudwatch", map[string]interface{}{"cloudwatch": true}, true},
		{"cloudfront", map[string]interface{}{"cloudfront": true}, true},
		{"none", map[string]interface{}{}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			opts := planOnly(t, c.vars)
			plan := terraform.InitAndPlanAndShowWithStructContext(t, t.Context(), opts)
			for _, addr := range []string{policy, attach} {
				_, got := plan.ResourcePlannedValuesMap[addr]
				if got != c.want {
					t.Errorf("%s: %s planned = %v, want %v", c.name, addr, got, c.want)
				}
			}
		})
	}
}

// policy_chars must be known at plan for the managed policies even when the apply user is new,
// which leaves the trust policy (it names the user's ARN) unknown. If one unknown entry made the
// whole map unknown, every managed-policy guard would be deferred to apply (plan review, B1).
func TestPolicyCharsKnownAtPlan(t *testing.T) {
	t.Parallel()
	opts := planOnly(t, map[string]interface{}{"all_flags": true})
	plan := terraform.InitAndPlanAndShowWithStructContext(t, t.Context(), opts)

	change, ok := plan.RawPlan.OutputChanges["policy_chars"]
	if !ok {
		t.Fatal("no policy_chars output in the plan")
	}
	after, ok := change.After.(map[string]interface{})
	if !ok {
		t.Fatalf("policy_chars after = %#v, want a map with known managed-policy entries", change.After)
	}
	for _, k := range []string{"apply_1", "apply_2", "apply_3"} {
		n, isNum := after[k].(float64)
		if !isNum || n <= 0 || n >= awsManagedPolicyMaxChars {
			t.Errorf("policy_chars[%q] = %#v, want a known number in (0, 6144)", k, after[k])
		}
	}
	unknown, _ := change.AfterUnknown.(map[string]interface{})
	for k, v := range unknown {
		if v == true && k != "apply_trust" {
			t.Errorf("policy_chars[%q] is unknown at plan; only apply_trust may be", k)
		}
	}
	if unknown["apply_trust"] != true {
		t.Errorf("policy_chars[apply_trust] known at plan (%#v); with a new user it should not be, "+
			"so this test is not exercising the unknown case", after["apply_trust"])
	}
}

// A caller's KMS key whose policy grants the apply role, passed back in as the backend S3 policy's
// key, must still plan. Every size check reading one shared local made the apply role depend on the
// backend documents, and so on that key: a cycle the module did not have before (#230 review).
func TestNoCycleThroughBackendKey(t *testing.T) {
	t.Parallel()
	opts := planFixture(t, "test/fixtures/no_cycle", nil)
	if _, err := terraform.InitAndPlanContextE(t, t.Context(), opts); err != nil {
		t.Fatalf("plan failed; a key granting the apply role must not cycle through the size checks: %v", err)
	}
}
