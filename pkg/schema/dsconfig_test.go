package schema_test

import (
	_ "embed"
	"testing"

	"github.com/grafana/dsconfig/schema"
	sdkSchema "github.com/grafana/grafana-plugin-sdk-go/experimental/pluginschema"
	"github.com/grafana/iot-sitewise-datasource/pkg/models"
	"k8s.io/kube-openapi/pkg/spec3"
)

//go:embed dsconfig.json
var configSchemaJSON []byte

// Adds the `assumeRoleArn` spelling the editor writes (the SDK tags `assumeRoleARN`)
// and the PDC toggle the SDK reads but the backend struct lacks.
type settingsJSONModel struct {
	models.AWSSiteWiseDataSourceSetting
	AssumeRoleARN          string `json:"assumeRoleArn"`
	EnableSecureSocksProxy bool   `json:"enableSecureSocksProxy"`
}

// settingsExamples documents worked configurations, shaped as a datasource
// resource POST body: metadata.name, spec.jsonData, and secure.<field>.create
// for write-only secrets. All values are placeholders.
var settingsExamples = &sdkSchema.SettingsExamples{
	Examples: map[string]*spec3.Example{
		"keys": {
			ExampleProps: spec3.ExampleProps{
				Summary:     "AWS access and secret key",
				Description: "Standard AWS authentication with an access key pair against a public AWS region.",
				Value: map[string]any{
					"metadata": map[string]any{"name": "my-datasource"},
					"spec": map[string]any{
						"jsonData": map[string]any{
							"authType":      "keys",
							"defaultRegion": "us-east-1",
						},
					},
					"secure": map[string]any{
						"accessKey": map[string]any{"create": "<access-key-id>"},
						"secretKey": map[string]any{"create": "<secret-access-key>"},
					},
				},
			},
		},
		"edge": {
			ExampleProps: spec3.ExampleProps{
				Summary:     "Edge gateway (standard authentication)",
				Description: "Edge mode (defaultRegion `Edge`) requires an endpoint and the gateway's PEM certificate. The Standard mode reuses the AWS authentication provider.",
				Value: map[string]any{
					"metadata": map[string]any{"name": "my-datasource"},
					"spec": map[string]any{
						"jsonData": map[string]any{
							"authType":      "keys",
							"defaultRegion": "Edge",
							"endpoint":      "https://my-edge-gateway.example.com",
							"edgeAuthMode":  "default",
						},
					},
					"secure": map[string]any{
						"accessKey": map[string]any{"create": "<access-key-id>"},
						"secretKey": map[string]any{"create": "<secret-access-key>"},
						"cert":      map[string]any{"create": "-----BEGIN CERTIFICATE-----\n...\n-----END CERTIFICATE-----\n"},
					},
				},
			},
		},
		"edge-ldap": {
			ExampleProps: spec3.ExampleProps{
				Summary:     "Edge gateway (LDAP authentication)",
				Description: "Edge mode authenticating against the gateway's proxy. Set edgeAuthMode to `linux` for Linux-based authentication instead of `ldap`.",
				Value: map[string]any{
					"metadata": map[string]any{"name": "my-datasource"},
					"spec": map[string]any{
						"jsonData": map[string]any{
							"defaultRegion": "Edge",
							"endpoint":      "https://my-edge-gateway.example.com",
							"edgeAuthMode":  "ldap",
							"edgeAuthUser":  "my-user",
						},
					},
					"secure": map[string]any{
						"edgeAuthPass": map[string]any{"create": "<password>"},
						"cert":         map[string]any{"create": "-----BEGIN CERTIFICATE-----\n...\n-----END CERTIFICATE-----\n"},
					},
				},
			},
		},
	},
}

//go:generate go test -run TestPlugin -generateArtifacts
func TestPlugin(t *testing.T) {
	schema.RunPluginTests(t, schema.PluginUnderTest{
		ID:                "grafana-iot-sitewise-datasource",
		ConfigSchemaJSON:  configSchemaJSON,
		SettingsJSONModel: settingsJSONModel{},
		SecureKeys:        []string{"accessKey", "secretKey", "sessionToken", "proxyPassword", "edgeAuthPass", "cert"},
		SettingsExamples:  settingsExamples,
	})
}
