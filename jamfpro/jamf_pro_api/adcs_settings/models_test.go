package adcs_settings

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUnit_AdcsSettings_CertDataIsString(t *testing.T) {
	body, err := json.Marshal(ResourceAdcsCert{Filename: "a.p12", Data: "Zm9v"})
	require.NoError(t, err)
	require.JSONEq(t, `{"filename":"a.p12","data":"Zm9v"}`, string(body))
}
