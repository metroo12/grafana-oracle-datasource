package main

import (
	"example.com/oracle-grafana-plugin/pkg/plugin"
	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/backend/datasource"
	"os"
)

func main() {
	if err := datasource.Manage("custom-oracle-datasource", plugin.NewDatasource, datasource.ManageOpts{}); err != nil {
		backend.Logger.Error("Plugin stopped", "error", err)
		os.Exit(1)
	}
}
