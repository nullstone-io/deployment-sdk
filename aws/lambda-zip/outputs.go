package lambda_zip

import (
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/nullstone-io/deployment-sdk/aws"
	"github.com/nullstone-io/deployment-sdk/aws/creds"
	nslambda "github.com/nullstone-io/deployment-sdk/aws/lambda"
	"github.com/nullstone-io/deployment-sdk/outputs"
	"gopkg.in/nullstone-io/go-api-client.v0/types"
)

const (
	KeyTemplateAppVersion = "{{app-version}}"
)

type Outputs struct {
	Region               string            `ns:"region"`
	Deployer             nsaws.IamIdentity `ns:"deployer"`
	LambdaArn            string            `ns:"lambda_arn"`
	LambdaName           string            `ns:"lambda_name"`
	ArtifactsBucketName  string            `ns:"artifacts_bucket_name"`
	ArtifactsKeyTemplate string            `ns:"artifacts_key_template"`
	// LambdaAlias is the alias that triggers use to invoke the function.
	// When set, a deploy only takes effect once this alias points at the newly published version.
	// When empty, triggers invoke the function directly ($LATEST).
	LambdaAlias string `ns:"lambda_alias,optional"`
	// LambdaVersionsToKeep is how many published versions remain after a deploy, counting the live one.
	// Only used when LambdaAlias is set. When the module does not emit it, nslambda.DefaultVersionsToKeep is used.
	LambdaVersionsToKeep *int `ns:"lambda_versions_to_keep,optional"`
}

// VersionsToKeep returns how many published versions to retain after a deploy.
// usingDefault is true when the module did not emit `lambda_versions_to_keep`.
func (o Outputs) VersionsToKeep() (keep int, usingDefault bool) {
	return nslambda.VersionsToKeep(o.LambdaVersionsToKeep)
}

func (o *Outputs) InitializeCreds(source outputs.RetrieverSource, ws *types.Workspace) {
	credsFactory := creds.NewProviderFactory(source, ws.StackId, ws.BlockId, ws.EnvId)
	o.Deployer.RemoteProvider = credsFactory(types.AutomationPurposeDeploy, "deployer")
}

func (o Outputs) FunctionName() string {
	return o.LambdaName
}

func (o Outputs) ArtifactsKey(appVersion string) string {
	tmpl := o.ArtifactsKeyTemplate
	if tmpl == "" {
		tmpl = "{{app-version}}"
	}
	return strings.Replace(tmpl, KeyTemplateAppVersion, appVersion, -1)
}

func (o Outputs) DeployerAwsConfig() aws.Config {
	return nsaws.NewConfig(o.Deployer, o.Region)
}
