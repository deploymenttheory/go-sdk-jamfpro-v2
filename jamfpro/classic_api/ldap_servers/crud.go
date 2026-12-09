package ldap_servers

import (
	"context"
	"fmt"
	"net/url"

	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/client"
	"github.com/deploymenttheory/go-sdk-jamfpro-v2/jamfpro/constants"
	"resty.dev/v3"
)

type (
	// Service handles communication with the LDAP servers-related Classic API methods.
	//
	// Classic API docs: https://developer.jamf.com/jamf-pro/reference/ldapservers
	LdapServers struct {
		client client.Client
	}
)

// NewService returns a new LDAP servers Service backed by the provided HTTP client.
func NewLdapServers(client client.Client) *LdapServers {
	return &LdapServers{client: client}
}

// -----------------------------------------------------------------------------
// Classic API - LDAP Servers CRUD Operations
// -----------------------------------------------------------------------------

// List returns all LDAP servers.
// URL: GET /JSSResource/ldapservers
// https://developer.jamf.com/jamf-pro/reference/findldapservers
func (s *LdapServers) List(ctx context.Context) (*ListResponse, *resty.Response, error) {
	var result ListResponse

	endpoint := constants.EndpointClassicLDAPServers

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationXML).
		SetHeader("Content-Type", constants.ApplicationXML).
		SetResult(&result).
		Get(endpoint)

	if err != nil {
		return nil, resp, err
	}

	return &result, resp, nil
}

// GetByID returns the specified LDAP server by ID.
// URL: GET /JSSResource/ldapservers/id/{id}
// https://developer.jamf.com/jamf-pro/reference/findldapserversbyid
func (s *LdapServers) GetByID(ctx context.Context, id int) (*ResourceLDAPServer, *resty.Response, error) {
	if id <= 0 {
		return nil, nil, fmt.Errorf("LDAP server ID must be a positive integer")
	}

	var result ResourceLDAPServer

	endpoint := fmt.Sprintf("%s/id/%d", constants.EndpointClassicLDAPServers, id)

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationXML).
		SetHeader("Content-Type", constants.ApplicationXML).
		SetResult(&result).
		Get(endpoint)

	if err != nil {
		return nil, resp, err
	}

	return &result, resp, nil
}

// GetByName returns the specified LDAP server by name.
// URL: GET /JSSResource/ldapservers/name/{name}
// https://developer.jamf.com/jamf-pro/reference/findldapserversbyname
func (s *LdapServers) GetByName(ctx context.Context, name string) (*ResourceLDAPServer, *resty.Response, error) {
	if name == "" {
		return nil, nil, fmt.Errorf("LDAP server name is required")
	}

	var result ResourceLDAPServer

	endpoint := fmt.Sprintf("%s/name/%s", constants.EndpointClassicLDAPServers, name)

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationXML).
		SetHeader("Content-Type", constants.ApplicationXML).
		SetResult(&result).
		Get(endpoint)

	if err != nil {
		return nil, resp, err
	}

	return &result, resp, nil
}

// Create creates a new LDAP server.
// URL: POST /JSSResource/ldapservers/id/0
// Returns a ListItem with the created server's ID and name (not the full resource).
// https://developer.jamf.com/jamf-pro/reference/createldapserverbyid
func (s *LdapServers) Create(ctx context.Context, request *RequestLDAPServer) (*ListItem, *resty.Response, error) {
	if request == nil {
		return nil, nil, fmt.Errorf("request is required")
	}

	var createResp CreateResponse

	endpoint := fmt.Sprintf("%s/id/0", constants.EndpointClassicLDAPServers)

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationXML).
		SetHeader("Content-Type", constants.ApplicationXML).
		SetBody(request).
		SetResult(&createResp).
		Post(endpoint)

	if err != nil {
		return nil, resp, err
	}

	result := &ListItem{
		ID:   createResp.ID,
		Name: request.Connection.Name,
	}

	return result, resp, nil
}

// UpdateByID updates the specified LDAP server by ID.
// URL: PUT /JSSResource/ldapservers/id/{id}
// https://developer.jamf.com/jamf-pro/reference/updateldapserverbyid
func (s *LdapServers) UpdateByID(ctx context.Context, id int, request *RequestLDAPServer) (*ResourceLDAPServer, *resty.Response, error) {
	if id <= 0 {
		return nil, nil, fmt.Errorf("LDAP server ID must be a positive integer")
	}

	if request == nil {
		return nil, nil, fmt.Errorf("request is required")
	}

	var result ResourceLDAPServer

	endpoint := fmt.Sprintf("%s/id/%d", constants.EndpointClassicLDAPServers, id)

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationXML).
		SetHeader("Content-Type", constants.ApplicationXML).
		SetBody(request).
		SetResult(&result).
		Put(endpoint)

	if err != nil {
		return nil, resp, err
	}

	return &result, resp, nil
}

// UpdateByName updates the specified LDAP server by name.
// URL: PUT /JSSResource/ldapservers/name/{name}
// https://developer.jamf.com/jamf-pro/reference/updateldapserverbyname
func (s *LdapServers) UpdateByName(ctx context.Context, name string, request *RequestLDAPServer) (*ResourceLDAPServer, *resty.Response, error) {
	if name == "" {
		return nil, nil, fmt.Errorf("LDAP server name is required")
	}

	if request == nil {
		return nil, nil, fmt.Errorf("request is required")
	}

	var result ResourceLDAPServer

	endpoint := fmt.Sprintf("%s/name/%s", constants.EndpointClassicLDAPServers, name)

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationXML).
		SetHeader("Content-Type", constants.ApplicationXML).
		SetBody(request).
		SetResult(&result).
		Put(endpoint)

	if err != nil {
		return nil, resp, err
	}

	return &result, resp, nil
}

// DeleteByID removes the specified LDAP server by ID.
// URL: DELETE /JSSResource/ldapservers/id/{id}
// https://developer.jamf.com/jamf-pro/reference/deleteldapserverbyid
func (s *LdapServers) DeleteByID(ctx context.Context, id int) (*resty.Response, error) {
	if id <= 0 {
		return nil, fmt.Errorf("LDAP server ID must be a positive integer")
	}

	endpoint := fmt.Sprintf("%s/id/%d", constants.EndpointClassicLDAPServers, id)

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationXML).
		Delete(endpoint)

	if err != nil {
		return resp, err
	}

	return resp, nil
}

// DeleteByName removes the specified LDAP server by name.
// URL: DELETE /JSSResource/ldapservers/name/{name}
// https://developer.jamf.com/jamf-pro/reference/deleteldapserverbyname
func (s *LdapServers) DeleteByName(ctx context.Context, name string) (*resty.Response, error) {
	if name == "" {
		return nil, fmt.Errorf("LDAP server name is required")
	}

	endpoint := fmt.Sprintf("%s/name/%s", constants.EndpointClassicLDAPServers, name)

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationXML).
		Delete(endpoint)

	if err != nil {
		return resp, err
	}

	return resp, nil
}

// LookupUsersByID looks up users on the specified LDAP server by ID.
// URL: GET /JSSResource/ldapservers/id/{id}/user/{user}
// https://developer.jamf.com/jamf-pro/reference/findldapserveruserbyid
func (s *LdapServers) LookupUsersByID(ctx context.Context, id int, user string) (*LookupUsersResponse, *resty.Response, error) {
	if id <= 0 {
		return nil, nil, fmt.Errorf("LDAP server ID must be a positive integer")
	}

	if user == "" {
		return nil, nil, fmt.Errorf("user is required")
	}

	var result LookupUsersResponse

	endpoint := fmt.Sprintf("%s/id/%d/user/%s", constants.EndpointClassicLDAPServers, id, url.PathEscape(user))

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationXML).
		SetResult(&result).
		Get(endpoint)

	if err != nil {
		return nil, resp, err
	}

	return &result, resp, nil
}

// LookupGroupsByID looks up groups on the specified LDAP server by ID.
// URL: GET /JSSResource/ldapservers/id/{id}/group/{group}
// https://developer.jamf.com/jamf-pro/reference/findldapservergroupbyid
func (s *LdapServers) LookupGroupsByID(ctx context.Context, id int, group string) (*LookupGroupsResponse, *resty.Response, error) {
	if id <= 0 {
		return nil, nil, fmt.Errorf("LDAP server ID must be a positive integer")
	}

	if group == "" {
		return nil, nil, fmt.Errorf("group is required")
	}

	var result LookupGroupsResponse

	endpoint := fmt.Sprintf("%s/id/%d/group/%s", constants.EndpointClassicLDAPServers, id, url.PathEscape(group))

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationXML).
		SetResult(&result).
		Get(endpoint)

	if err != nil {
		return nil, resp, err
	}

	return &result, resp, nil
}

// LookupGroupMembershipByID looks up users in a group on the specified LDAP server by ID.
// URL: GET /JSSResource/ldapservers/id/{id}/group/{group}/user/{user}
// Multiple users may be given separated by commas.
// https://developer.jamf.com/jamf-pro/reference/findldapservergroupuserbyid
func (s *LdapServers) LookupGroupMembershipByID(ctx context.Context, id int, group, user string) (*LookupUsersResponse, *resty.Response, error) {
	if id <= 0 {
		return nil, nil, fmt.Errorf("LDAP server ID must be a positive integer")
	}

	if group == "" {
		return nil, nil, fmt.Errorf("group is required")
	}

	if user == "" {
		return nil, nil, fmt.Errorf("user is required")
	}

	var result LookupUsersResponse

	endpoint := fmt.Sprintf("%s/id/%d/group/%s/user/%s", constants.EndpointClassicLDAPServers, id, url.PathEscape(group), url.PathEscape(user))

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationXML).
		SetResult(&result).
		Get(endpoint)

	if err != nil {
		return nil, resp, err
	}

	return &result, resp, nil
}

// LookupUsersByName looks up users on the specified LDAP server by name.
// URL: GET /JSSResource/ldapservers/name/{name}/user/{user}
// https://developer.jamf.com/jamf-pro/reference/findldapserveruserbyname
func (s *LdapServers) LookupUsersByName(ctx context.Context, name, user string) (*LookupUsersResponse, *resty.Response, error) {
	if name == "" {
		return nil, nil, fmt.Errorf("LDAP server name is required")
	}

	if user == "" {
		return nil, nil, fmt.Errorf("user is required")
	}

	var result LookupUsersResponse

	endpoint := fmt.Sprintf("%s/name/%s/user/%s", constants.EndpointClassicLDAPServers, url.PathEscape(name), url.PathEscape(user))

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationXML).
		SetResult(&result).
		Get(endpoint)

	if err != nil {
		return nil, resp, err
	}

	return &result, resp, nil
}

// LookupGroupsByName looks up groups on the specified LDAP server by name.
// URL: GET /JSSResource/ldapservers/name/{name}/group/{group}
// https://developer.jamf.com/jamf-pro/reference/findldapservergroupbyname
func (s *LdapServers) LookupGroupsByName(ctx context.Context, name, group string) (*LookupGroupsResponse, *resty.Response, error) {
	if name == "" {
		return nil, nil, fmt.Errorf("LDAP server name is required")
	}

	if group == "" {
		return nil, nil, fmt.Errorf("group is required")
	}

	var result LookupGroupsResponse

	endpoint := fmt.Sprintf("%s/name/%s/group/%s", constants.EndpointClassicLDAPServers, url.PathEscape(name), url.PathEscape(group))

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationXML).
		SetResult(&result).
		Get(endpoint)

	if err != nil {
		return nil, resp, err
	}

	return &result, resp, nil
}

// LookupGroupMembershipByName looks up users in a group on the specified LDAP server by name.
// URL: GET /JSSResource/ldapservers/name/{name}/group/{group}/user/{user}
// Multiple users may be given separated by commas.
// https://developer.jamf.com/jamf-pro/reference/findldapservergroupuserbyname
func (s *LdapServers) LookupGroupMembershipByName(ctx context.Context, name, group, user string) (*LookupUsersResponse, *resty.Response, error) {
	if name == "" {
		return nil, nil, fmt.Errorf("LDAP server name is required")
	}

	if group == "" {
		return nil, nil, fmt.Errorf("group is required")
	}

	if user == "" {
		return nil, nil, fmt.Errorf("user is required")
	}

	var result LookupUsersResponse

	endpoint := fmt.Sprintf("%s/name/%s/group/%s/user/%s", constants.EndpointClassicLDAPServers, url.PathEscape(name), url.PathEscape(group), url.PathEscape(user))

	resp, err := s.client.NewRequest(ctx).
		SetHeader("Accept", constants.ApplicationXML).
		SetResult(&result).
		Get(endpoint)

	if err != nil {
		return nil, resp, err
	}

	return &result, resp, nil
}
