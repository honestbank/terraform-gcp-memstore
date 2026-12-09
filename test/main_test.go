package test

import (
	"os"
	"testing"

	"github.com/gruntwork-io/terratest/modules/terraform"
	test_structure "github.com/gruntwork-io/terratest/modules/test-structure"
	"github.com/stretchr/testify/assert"
)

// testGoogleProject is a project in the terraform automated testing folder. GOOGLE_CREDENTIALS is set by the
// terratest workflow.
const testGoogleProject = "compute-df9f"

func TestTerraformCreateGCPMemstore(t *testing.T) {
	t.Parallel()

	t.Run("create redis with public ip", func(t *testing.T) {
		t.Parallel()

		testDirectory := test_structure.CopyTerraformFolderToTemp(t, "..", "examples/create_redis_public_ip")

		// retryable errors in terraform testing.
		terraformOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
			TerraformDir: testDirectory,
			Vars: map[string]interface{}{
				"google_region":  "asia-southeast2",
				"google_project": testGoogleProject,
			},
			// Passed as TF_VAR_* so the key never appears in logged command lines.
			EnvVars: map[string]string{
				"TF_VAR_google_credentials": os.Getenv("GOOGLE_CREDENTIALS"),
			},
		})

		defer terraform.Destroy(t, terraformOptions)

		terraform.InitAndApply(t, terraformOptions)

		var output string

		output = terraform.Output(t, terraformOptions, "id")
		assert.NotEmpty(t, output)

		output = terraform.Output(t, terraformOptions, "name")
		assert.NotEmpty(t, output)

		output = terraform.Output(t, terraformOptions, "host")
		assert.NotEmpty(t, output)

		output = terraform.Output(t, terraformOptions, "port")
		assert.NotEmpty(t, output)

	})

}

func TestTerraformCreateGCPMemstoreBasic(t *testing.T) {
	t.Parallel()

	t.Run("create BASIC tier Redis with public ip", func(t *testing.T) {
		t.Parallel()

		testDirectory := test_structure.CopyTerraformFolderToTemp(t, "..", "examples/create_redis_basic_instance")

		// retryable errors in terraform testing.
		terraformOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
			TerraformDir: testDirectory,
			Vars: map[string]interface{}{
				"google_region":  "asia-southeast2",
				"google_project": testGoogleProject,
			},
			// Passed as TF_VAR_* so the key never appears in logged command lines.
			EnvVars: map[string]string{
				"TF_VAR_google_credentials": os.Getenv("GOOGLE_CREDENTIALS"),
			},
		})

		defer terraform.Destroy(t, terraformOptions)

		terraform.InitAndApply(t, terraformOptions)

		var output string

		output = terraform.Output(t, terraformOptions, "id")
		assert.NotEmpty(t, output)

		output = terraform.Output(t, terraformOptions, "name")
		assert.NotEmpty(t, output)

		output = terraform.Output(t, terraformOptions, "host")
		assert.NotEmpty(t, output)

		output = terraform.Output(t, terraformOptions, "port")
		assert.NotEmpty(t, output)

	})

}
