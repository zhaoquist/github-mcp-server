package github

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	ghErrors "github.com/github/github-mcp-server/v2/pkg/errors"
	"github.com/github/github-mcp-server/v2/pkg/inventory"
	"github.com/github/github-mcp-server/v2/pkg/scopes"
	"github.com/github/github-mcp-server/v2/pkg/utils"
	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// AdministrationOutput contains the supported settings and operation results.
// Pointer fields preserve explicit false values and distinguish omitted settings.
type AdministrationOutput struct {
	Status              string  `json:"status"`
	HTTPStatus          int     `json:"http_status"`
	ID                  *int64  `json:"id,omitempty"`
	Name                *string `json:"name,omitempty"`
	FullName            *string `json:"full_name,omitempty"`
	Login               *string `json:"login,omitempty"`
	Description         *string `json:"description,omitempty"`
	DefaultBranch       *string `json:"default_branch,omitempty"`
	Private             *bool   `json:"private,omitempty"`
	Visibility          *string `json:"visibility,omitempty"`
	Fork                *bool   `json:"fork,omitempty"`
	HasIssues           *bool   `json:"has_issues,omitempty"`
	HasWiki             *bool   `json:"has_wiki,omitempty"`
	AllowAutoMerge      *bool   `json:"allow_auto_merge,omitempty"`
	DeleteBranchOnMerge *bool   `json:"delete_branch_on_merge,omitempty"`
	Company             *string `json:"company,omitempty"`
	Location            *string `json:"location,omitempty"`
	Blog                *string `json:"blog,omitempty"`
	Enabled             *bool   `json:"enabled,omitempty"`
	EnabledRepositories *string `json:"enabled_repositories,omitempty"`
	AllowedActions      *string `json:"allowed_actions,omitempty"`
	SHA                 *string `json:"sha,omitempty"`
	MergeType           *string `json:"merge_type,omitempty"`
	Message             *string `json:"message,omitempty"`
	WorkflowRunID       *int64  `json:"workflow_run_id,omitempty"`
	RunURL              *string `json:"run_url,omitempty"`
	HTMLURL             *string `json:"html_url,omitempty"`
}

var administrationMetadata = inventory.ToolsetMetadata{
	ID: "administration", Description: "Opt-in repository and organization administration", Icon: "law",
}

var adminSegment = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]{0,99}$`)

func adminPathSegment(value string) bool {
	return adminSegment.MatchString(value) && value != "." && value != ".."
}

type adminOperation struct {
	name, description, method, suffix string
	org                               bool
	fields                            map[string]*jsonschema.Schema
	required                          []string
}

func adminString(description string) *jsonschema.Schema {
	return &jsonschema.Schema{Type: "string", Description: description}
}
func adminBool(description string) *jsonschema.Schema {
	return &jsonschema.Schema{Type: "boolean", Description: description}
}
func adminEnum(description string, values ...any) *jsonschema.Schema {
	return &jsonschema.Schema{Type: "string", Description: description, Enum: values}
}

func administrationTools() []inventory.ServerTool {
	operations := []adminOperation{
		{name: "get_repository_settings", description: "Read repository settings", method: "GET"},
		{name: "update_repository", description: "Update explicitly supplied repository settings; does not change visibility or delete repositories", method: "PATCH", fields: map[string]*jsonschema.Schema{
			"default_branch": adminString("Existing branch to make default"), "description": adminString("Repository description"), "has_issues": adminBool("Enable issues"), "has_wiki": adminBool("Enable wiki"), "allow_auto_merge": adminBool("Allow auto merge"), "delete_branch_on_merge": adminBool("Delete head branches after merge"),
		}},
		{name: "sync_fork", description: "Synchronize a fork branch using GitHub merge-upstream; may create a merge commit, not a force push. For exact mirror parity use a separately verified fast-forward ref update.", method: "POST", suffix: "/merge-upstream", fields: map[string]*jsonschema.Schema{"branch": adminString("Fork branch to synchronize")}, required: []string{"branch"}},
		{name: "get_actions_permissions", description: "Read repository Actions permissions", method: "GET", suffix: "/actions/permissions"},
		{name: "set_actions_permissions", description: "Set repository Actions enabled status and allowed actions policy", method: "PUT", suffix: "/actions/permissions", fields: map[string]*jsonschema.Schema{"enabled": adminBool("Enable GitHub Actions"), "allowed_actions": adminEnum("Allowed actions policy", "all", "local_only", "selected")}, required: []string{"enabled"}},
		{name: "enable_workflow", description: "Enable a specific Actions workflow", method: "PUT", suffix: "/actions/workflows/{workflow}/enable", fields: map[string]*jsonschema.Schema{"workflow": adminString("Workflow ID or filename")}, required: []string{"workflow"}},
		{name: "dispatch_workflow", description: "Dispatch an existing workflow on a specified branch or tag; may execute code with repository permissions", method: "POST", suffix: "/actions/workflows/{workflow}/dispatches", fields: map[string]*jsonschema.Schema{"workflow": adminString("Workflow ID or filename"), "ref": adminString("Branch or tag"), "inputs": {Type: "object", AdditionalProperties: &jsonschema.Schema{Type: "string"}, Description: "Workflow input strings"}}, required: []string{"workflow", "ref"}},
		{name: "get_organization_settings", description: "Read organization settings", method: "GET", org: true},
		{name: "update_organization", description: "Update explicitly supplied organization profile settings", method: "PATCH", org: true, fields: map[string]*jsonschema.Schema{"name": adminString("Display name"), "description": adminString("Organization description"), "company": adminString("Company"), "location": adminString("Location"), "blog": adminString("Website")}},
		{name: "get_organization_actions_permissions", description: "Read organization Actions permissions", method: "GET", org: true, suffix: "/actions/permissions"},
		{name: "set_organization_actions_permissions", description: "Set organization-wide Actions policy", method: "PUT", org: true, suffix: "/actions/permissions", fields: map[string]*jsonschema.Schema{"enabled_repositories": adminEnum("Repository eligibility", "all", "none", "selected"), "allowed_actions": adminEnum("Allowed actions policy", "all", "local_only", "selected")}, required: []string{"enabled_repositories"}},
	}
	result := make([]inventory.ServerTool, 0, len(operations))
	for _, op := range operations {
		result = append(result, newAdministrationTool(op))
	}
	return result
}

func newAdministrationTool(op adminOperation) inventory.ServerTool {
	props := map[string]*jsonschema.Schema{"owner": adminString("Repository owner or organization")}
	required := []string{"owner"}
	if !op.org {
		props["repo"] = adminString("Repository name")
		required = append(required, "repo")
	}
	for k, v := range op.fields {
		props[k] = v
	}
	required = append(required, op.required...)
	access := scopes.RequireAll(scopes.Repo)
	if op.org {
		access = scopes.RequireAll(scopes.AdminOrg)
	}
	return NewTool[map[string]any, *AdministrationOutput](administrationMetadata, mcp.Tool{
		Name: op.name, Description: op.description,
		Annotations: &mcp.ToolAnnotations{Title: op.description, ReadOnlyHint: op.method == "GET", DestructiveHint: ToBoolPtr(op.method != "GET")},
		InputSchema: &jsonschema.Schema{Type: "object", Properties: props, Required: required, AdditionalProperties: &jsonschema.Schema{Not: &jsonschema.Schema{}}},
	}, access, func(ctx context.Context, deps ToolDependencies, _ *mcp.CallToolRequest, args map[string]any) (*mcp.CallToolResult, *AdministrationOutput, error) {
		owner, _ := args["owner"].(string)
		if !adminPathSegment(owner) {
			return utils.NewToolResultError("invalid owner"), nil, nil
		}
		path := "orgs/" + owner
		if !op.org {
			repo, _ := args["repo"].(string)
			if !adminPathSegment(repo) {
				return utils.NewToolResultError("invalid repository"), nil, nil
			}
			path = "repos/" + owner + "/" + repo
		}
		suffix := op.suffix
		if strings.Contains(suffix, "{workflow}") {
			workflow, _ := args["workflow"].(string)
			if !adminPathSegment(workflow) {
				return utils.NewToolResultError("invalid workflow ID or filename"), nil, nil
			}
			suffix = strings.ReplaceAll(suffix, "{workflow}", workflow)
		}
		payload := map[string]any{}
		for k := range op.fields {
			if k != "workflow" {
				if v, ok := args[k]; ok {
					payload[k] = v
				}
			}
		}
		var body any
		if op.method != "GET" && len(payload) > 0 {
			body = payload
		}
		if op.method == "PATCH" && len(payload) == 0 {
			return utils.NewToolResultError("supply at least one setting"), nil, nil
		}
		client, err := deps.GetClient(ctx)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to get GitHub client: %w", err)
		}
		request, err := client.NewRequest(ctx, op.method, path+suffix, body)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to construct GitHub request: %w", err)
		}
		var response AdministrationOutput
		resp, err := client.Do(request, &response)
		if resp != nil && resp.Body != nil {
			defer func() { _ = resp.Body.Close() }()
		}
		if err != nil {
			return ghErrors.NewGitHubAPIErrorResponse(ctx, "administration request failed", resp, err), nil, nil
		}
		response.Status = "success"
		response.HTTPStatus = resp.StatusCode
		return MarshalledTextResult(response), &response, nil
	})
}
