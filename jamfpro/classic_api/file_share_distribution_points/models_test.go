package file_share_distribution_points

import (
	"encoding/xml"
	"testing"

	"github.com/stretchr/testify/require"
)

// Jamf Pro keeps the old value of an element that is left out.
func TestUnit_FileShareDistributionPoints_EmptyValuesAreSent(t *testing.T) {
	body, err := xml.Marshal(RequestFileShareDistributionPoint{Name: "dp"})
	require.NoError(t, err)
	for _, element := range []string{
		"<ip_address></ip_address>", "<failover_point></failover_point>", "<share_name></share_name>",
		"<workgroup_or_domain></workgroup_or_domain>", "<share_port>0</share_port>", "<context></context>", "<port>0</port>",
		"<read_only_username></read_only_username>", "<read_only_password></read_only_password>",
		"<read_write_username></read_write_username>", "<read_write_password></read_write_password>",
		"<http_username></http_username>", "<http_password></http_password>",
		"<ipAddress></ipAddress>", "<failover_point_url></failover_point_url>", "<local_path></local_path>",
		"<ssh_username></ssh_username>", "<password></password>", "<connection_type></connection_type>",
		"<http_url></http_url>", "<protocol></protocol>",
	} {
		require.Contains(t, string(body), element)
	}
}

func TestUnit_FileShareDistributionPoints_CreateUpdateResponseAcceptsAnyRoot(t *testing.T) {
	for _, root := range []string{"file_share_distribution_point", "distribution_point"} {
		var out CreateUpdateResponse
		require.NoError(t, xml.Unmarshal([]byte("<"+root+"><id>7</id></"+root+">"), &out))
		require.Equal(t, 7, out.ID)
	}
}
