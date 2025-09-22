package streamblehttp

import (
	"context"

	"github.com/kydenul/log"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type SayHiParams struct {
	Type string `json:"type,omitempty"` // object
	Name string `json:"name"`
}

func SayHi(
	ctx context.Context,
	req *mcp.CallToolRequest,
	param *SayHiParams,
) (*mcp.CallToolResult, any, error) {
	_ = ctx
	log.Debugf("%+v\n%+v", *param, *req)

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: "Hi, " + param.Name,
			},
		},
	}, nil, nil
}
