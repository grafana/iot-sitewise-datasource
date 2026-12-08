package schema_test

import (
	_ "embed"
	"testing"

	"github.com/grafana/dsconfig/schema"
	"github.com/grafana/iot-sitewise-datasource/pkg/models"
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

//go:generate go test -run TestPlugin -generateArtifacts
func TestPlugin(t *testing.T) {
	schema.RunPluginTests(t, schema.PluginUnderTest{
		ID:                "grafana-iot-sitewise-datasource",
		ConfigSchemaJSON:  configSchemaJSON,
		SettingsJSONModel: settingsJSONModel{},
		SecureKeys:        []string{"accessKey", "secretKey", "sessionToken", "proxyPassword", "edgeAuthPass", "cert"},
	})
}
