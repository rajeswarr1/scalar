package main

import (
	"github.com/input-api/mcp-server/config"
	"github.com/input-api/mcp-server/models"
	tools_overrides "github.com/input-api/mcp-server/tools/overrides"
	tools_tag "github.com/input-api/mcp-server/tools/tag"
	tools_target "github.com/input-api/mcp-server/tools/target"
	tools_activecollection_value_servers_index "github.com/input-api/mcp-server/tools/activecollection_value_servers_index"
	tools_goodbye "github.com/input-api/mcp-server/tools/goodbye"
	tools_stream "github.com/input-api/mcp-server/tools/stream"
	tools_auth "github.com/input-api/mcp-server/tools/auth"
	tools_scalar_path "github.com/input-api/mcp-server/tools/scalar_path"
	tools_api "github.com/input-api/mcp-server/tools/api"
	tools_headers "github.com/input-api/mcp-server/tools/headers"
	tools_foobar "github.com/input-api/mcp-server/tools/foobar"
	tools_llms_txt "github.com/input-api/mcp-server/tools/llms_txt"
	tools_root "github.com/input-api/mcp-server/tools/root"
	tools_status "github.com/input-api/mcp-server/tools/status"
	tools_request "github.com/input-api/mcp-server/tools/request"
	tools_openapi_yaml "github.com/input-api/mcp-server/tools/openapi_yaml"
	tools_scalar_js "github.com/input-api/mcp-server/tools/scalar_js"
	tools_openapi_json "github.com/input-api/mcp-server/tools/openapi_json"
	tools_ping "github.com/input-api/mcp-server/tools/ping"
	tools_api_reference "github.com/input-api/mcp-server/tools/api_reference"
	tools_hello "github.com/input-api/mcp-server/tools/hello"
)

func GetAll(cfg *config.APIConfig) []models.Tool {
	return []models.Tool{
		tools_overrides.CreateGet_overridesTool(cfg),
		tools_tag.CreateDelete_tagTool(cfg),
		tools_target.CreateGet_targetTool(cfg),
		tools_activecollection_value_servers_index.CreateDelete_activecollection_value_serversindexTool(cfg),
		tools_goodbye.CreateDelete_goodbyeTool(cfg),
		tools_stream.CreateGet_streamTool(cfg),
		tools_auth.CreateHead_cookieTool(cfg),
		tools_scalar_path.CreateGet_scalar_pathTool(cfg),
		tools_api.CreateGetTool(cfg),
		tools_headers.CreateHead_originTool(cfg),
		tools_foobar.CreateGet_foobarTool(cfg),
		tools_llms_txt.CreateGet_llms_txtTool(cfg),
		tools_root.CreateGet_items_item_idTool(cfg),
		tools_root.CreateGet_scalarTool(cfg),
		tools_headers.CreateHead_x_scalar_cookieTool(cfg),
		tools_status.CreateGet_statusTool(cfg),
		tools_request.CreateDelete_requestTool(cfg),
		tools_openapi_yaml.CreateGet_openapi_yamlTool(cfg),
		tools_scalar_js.CreateGet_scalar_jsTool(cfg),
		tools_openapi_json.CreateGet_openapi_jsonTool(cfg),
		tools_ping.CreateGet_pingTool(cfg),
		tools_api_reference.CreateGet_api_reference_standalone_jsTool(cfg),
		tools_hello.CreatePost_helloTool(cfg),
	}
}
