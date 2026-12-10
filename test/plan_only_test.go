package test_test

import (
	"context"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/random"
	"github.com/gruntwork-io/terratest/modules/terraform"
	test_structure "github.com/gruntwork-io/terratest/modules/test-structure"
)

// planOnly copies the root to a temp dir and returns options for the plan_only fixture.
func planOnly(t *testing.T, vars map[string]interface{}) *terraform.Options {
	t.Helper()
	dir := test_structure.CopyTerraformFolderToTemp(t, "../", "test/fixtures/plan_only")
	all := map[string]interface{}{"namespace": strings.ToLower(random.UniqueID())}
	for k, v := range vars {
		all[k] = v
	}
	return &terraform.Options{TerraformDir: dir, Upgrade: false, NoColor: true, Vars: all}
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
			plan := terraform.InitAndPlanAndShowWithStructContext(t, context.Background(), opts)
			for _, addr := range []string{policy, attach} {
				_, got := plan.ResourcePlannedValuesMap[addr]
				if got != c.want {
					t.Errorf("%s: %s planned = %v, want %v", c.name, addr, got, c.want)
				}
			}
		})
	}
}
