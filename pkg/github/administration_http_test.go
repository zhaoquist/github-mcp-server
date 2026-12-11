package github

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/github/github-mcp-server/v2/pkg/inventory"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
)

func TestAdministrationHTTPContracts(t *testing.T) {
	cases := []struct {
		name, method, path, args, body, reply, expected string
		code                                            int
	}{
		{"get_repository_settings", "GET", "/repos/owner/repo", `{"owner":"owner","repo":"repo"}`, "", `{"default_branch":"main","has_issues":false,"private":true}`, `{"status":"success","http_status":200,"default_branch":"main","has_issues":false,"private":true}`, 200},
		{"update_repository", "PATCH", "/repos/owner/repo", `{"owner":"owner","repo":"repo","default_branch":"admin","has_issues":false}`, `{"default_branch":"admin","has_issues":false}`, `{"default_branch":"admin","has_issues":false}`, `{"status":"success","http_status":200,"default_branch":"admin","has_issues":false}`, 200},
		{"sync_fork", "POST", "/repos/owner/repo/merge-upstream", `{"owner":"owner","repo":"repo","branch":"main"}`, `{"branch":"main"}`, `{"merge_type":"fast-forward","message":"synced"}`, `{"status":"success","http_status":200,"merge_type":"fast-forward","message":"synced"}`, 200},
		{"get_actions_permissions", "GET", "/repos/owner/repo/actions/permissions", `{"owner":"owner","repo":"repo"}`, "", `{"enabled":false,"allowed_actions":"selected"}`, `{"status":"success","http_status":200,"enabled":false,"allowed_actions":"selected"}`, 200},
		{"set_actions_permissions", "PUT", "/repos/owner/repo/actions/permissions", `{"owner":"owner","repo":"repo","enabled":false,"allowed_actions":"selected"}`, `{"enabled":false,"allowed_actions":"selected"}`, "", `{"status":"success","http_status":204}`, 204},
		{"enable_workflow", "PUT", "/repos/owner/repo/actions/workflows/sync.yml/enable", `{"owner":"owner","repo":"repo","workflow":"sync.yml"}`, "", "", `{"status":"success","http_status":204}`, 204},
		{"dispatch_workflow", "POST", "/repos/owner/repo/actions/workflows/123/dispatches", `{"owner":"owner","repo":"repo","workflow":"123","ref":"main","inputs":{"mode":"check"}}`, `{"ref":"main","inputs":{"mode":"check"}}`, "", `{"status":"success","http_status":204}`, 204},
		{"get_organization_settings", "GET", "/orgs/owner", `{"owner":"owner"}`, "", `{"login":"owner","description":"Example"}`, `{"status":"success","http_status":200,"login":"owner","description":"Example"}`, 200},
		{"update_organization", "PATCH", "/orgs/owner", `{"owner":"owner","description":""}`, `{"description":""}`, `{"description":""}`, `{"status":"success","http_status":200,"description":""}`, 200},
		{"get_organization_actions_permissions", "GET", "/orgs/owner/actions/permissions", `{"owner":"owner"}`, "", `{"enabled_repositories":"selected","allowed_actions":"local_only"}`, `{"status":"success","http_status":200,"enabled_repositories":"selected","allowed_actions":"local_only"}`, 200},
		{"set_organization_actions_permissions", "PUT", "/orgs/owner/actions/permissions", `{"owner":"owner","enabled_repositories":"none"}`, `{"enabled_repositories":"none"}`, "", `{"status":"success","http_status":204}`, 204},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			called := 0
			client := MockHTTPClientWithHandlers(map[string]http.HandlerFunc{
				tc.method + " " + tc.path: func(w http.ResponseWriter, r *http.Request) {
					called++
					require.Equal(t, tc.method, r.Method)
					require.Equal(t, tc.path, r.URL.Path)
					if r.Body != nil {
						body, err := io.ReadAll(r.Body)
						require.NoError(t, err)
						if tc.body == "" {
							require.Empty(t, body)
						} else {
							require.JSONEq(t, tc.body, string(body))
						}
					} else {
						require.Empty(t, tc.body)
					}
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(tc.code)
					if tc.reply != "" {
						_, _ = w.Write([]byte(tc.reply))
					}
				},
			})
			deps := BaseDeps{Client: mustNewGHClient(t, client)}
			inv, err := inventory.NewBuilder().SetTools(administrationTools()).WithToolsets([]string{"administration"}).Build()
			require.NoError(t, err)
			server := mcp.NewServer(&mcp.Implementation{Name: "admin-test", Version: "v1"}, nil)
			server.AddReceivingMiddleware(InjectDepsMiddleware(deps))
			inv.RegisterTools(context.Background(), server, deps)
			session := connectCommentVisibilityClient(t, server, inventory.ProtocolVersionMultiRoundTrip)
			var args map[string]any
			require.NoError(t, json.Unmarshal([]byte(tc.args), &args))
			result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: tc.name, Arguments: args})
			require.NoError(t, err)
			require.False(t, result.IsError, result)
			require.Equal(t, 1, called)
			require.JSONEq(t, tc.expected, mustMarshalJSON(t, result.StructuredContent))
		})
	}
}

func TestAdministrationHTTPFailure(t *testing.T) {
	for _, status := range []int{403, 404, 409, 422} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			client := MockHTTPClientWithHandlers(map[string]http.HandlerFunc{
				"PATCH /repos/owner/repo": mockResponse(t, status, map[string]string{"message": "request rejected"}),
			})
			deps := BaseDeps{Client: mustNewGHClient(t, client)}
			for _, tool := range administrationTools() {
				if tool.Tool.Name != "update_repository" {
					continue
				}
				request := createMCPRequest(map[string]any{"owner": "owner", "repo": "repo", "default_branch": "admin"})
				result, err := tool.Handler(deps)(ContextWithDeps(context.Background(), deps), &request)
				require.NoError(t, err)
				require.True(t, result.IsError)
				return
			}
			t.Fatal("missing update_repository")
		})
	}
}
