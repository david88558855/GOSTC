package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"server/bootstrap"
	"server/global"
	"server/pkg/signal"
	_ "server/router"
	_ "server/task"
	_ "server/todo"
)

// [SOURCE] https://patorjk.com/software/taag/#p=display&h=0&v=0&f=ANSI%20Shadow&t=GOSTC
func init() {
	fmt.Println(`
 ██████╗  ██████╗ ███████╗████████╗ ██████╗
██╔════╝ ██╔═══██╗██╔════╝╚══██╔══╝██╔════╝
██║  ███╗██║   ██║███████╗   ██║   ██║     
██║   ██║██║   ██║╚════██║   ██║   ██║     
╚██████╔╝╚██████╔╝███████║   ██║   ╚██████╗
 ╚═════╝  ╚═════╝ ╚══════╝   ╚═╝    ╚═════╝
`)
}

func init() {
	RootCmd.AddCommand(&VersionCmd)
	RootCmd.AddCommand(&ServiceCmd)
	RootCmd.AddCommand(&ResetPasswdCmd)
	RootCmd.AddCommand(&CloseTotp)
	RootCmd.AddCommand(&MigrateCmd)
	for _, cmd := range []*cobra.Command{
		&RootCmd,
		&VersionCmd,
		&ServiceCmd,
		&ResetPasswdCmd,
		&CloseTotp,
		&MigrateCmd,
	} {
		cmd.Flags().StringVarP(&global.BASE_PATH, "path", "p", "", "应用运行目录")
		cmd.Flags().StringVarP(&global.LOGGER_LEVEL, "log-level", "", "warn", "日志级别 debug|info|warn|error|fatal")
		cmd.Flags().BoolVarP(&global.FLAG_DEV, "dev", "d", false, "以开发模式运行")
		cmd.Flags().BoolVarP(&global.FLAG_TLS, "tls", "", false, "启用 HTTPS（默认自动生成自签证书）")
		cmd.Flags().StringVarP(&global.TLS_CERT, "tls-cert", "", "", "TLS 证书文件路径（不指定则自动生成自签证书）")
		cmd.Flags().StringVarP(&global.TLS_KEY, "tls-key", "", "", "TLS 私钥文件路径（需与 --tls-cert 成对使用）")
		cmd.Flags().IntVarP(&global.PORT, "port", "", 0, "监听端口（覆盖配置文件与环境变量中的端口，范围 1-65535）")
		cmd.Flags().BoolP("help", "h", false, "显示帮助信息")
	}
}

var RootCmd = cobra.Command{
	Use: "",
	Run: func(cmd *cobra.Command, args []string) {
		global.Init()
		// 记录 --port 是否被显式传入（PORT 的零值 0 本身有歧义：未传 vs 显式传 0）
		global.PORT_SET = cmd.Flags().Changed("port")

		bootstrap.InitLogger()
		bootstrap.InitConfig()
		bootstrap.InitJwt()
		bootstrap.InitPersistence()
		bootstrap.InitMemory()
		bootstrap.InitTodo()
		bootstrap.InitTask()
		bootstrap.InitRouter()
		bootstrap.InitServer()

		<-signal.Free()
		bootstrap.Release()
	},
}
