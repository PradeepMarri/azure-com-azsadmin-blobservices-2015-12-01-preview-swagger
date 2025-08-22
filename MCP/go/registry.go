package main

import (
	"github.com/storagemanagementclient/mcp-server/config"
	"github.com/storagemanagementclient/mcp-server/models"
	tools_blobservices "github.com/storagemanagementclient/mcp-server/tools/blobservices"
)

func GetAll(cfg *config.APIConfig) []models.Tool {
	return []models.Tool{
		tools_blobservices.CreateBlobservices_listmetricdefinitionsTool(cfg),
		tools_blobservices.CreateBlobservices_listmetricsTool(cfg),
		tools_blobservices.CreateBlobservices_getTool(cfg),
	}
}
