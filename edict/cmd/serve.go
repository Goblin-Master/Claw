/*
Copyright © 2026 edict authors

*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// serveCmd 表示serve命令
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Starts the server",
	Long:  "Starts a demo server with configuration from Viper",
	RunE: func(cmd *cobra.Command, args []string) error {
		// 从Viper获取配置值，而不是直接从标志获取
		port := viper.GetInt("port")
		host := viper.GetString("host")
		fmt.Printf("Starting server on %s:%d\n", host, port)
		// 在实际应用中，这里会启动一个服务器
		return nil
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)

	// 为'serve'命令定义本地标志
	serveCmd.Flags().Int("port", 8080, "Port to run the server on")
	serveCmd.Flags().String("host", "localhost", "Host to run the server on")

	// 绑定标志到Viper配置键
	viper.BindPFlag("port", serveCmd.Flags().Lookup("port"))
	viper.BindPFlag("host", serveCmd.Flags().Lookup("host"))

	// 设置默认值
	viper.SetDefault("port", 8080)
	viper.SetDefault("host", "localhost")
}