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
		cmd.Flags().StringVarP(&global.LICENCE, "licence", "l", "", "应用授权码")
		cmd.Flags().StringVarP(&global.LICENCE_URL, "licence-url", "", "https://licence.sian.one", "授权服务地址")
		cmd.Flags().StringVarP(&global.LICENCE_FILE, "licence-file", "", "", "从文件加载授权")
		cmd.Flags().StringVarP(&global.LICENCE_PROXY, "licence-proxy", "", "", "加载授权时使用的 HTTP 代理，示例：http://username:password@proxy.example.com:8080")
		cmd.Flags().BoolVarP(&global.FLAG_TLS, "tls", "", false, "启用 HTTPS（默认自动生成自签证书）")
		cmd.Flags().StringVarP(&global.TLS_CERT, "tls-cert", "", "", "TLS 证书文件路径（不指定则自动生成自签证书）")
		cmd.Flags().StringVarP(&global.TLS_KEY, "tls-key", "", "", "TLS 私钥文件路径（需与 --tls-cert 成对使用）")
		cmd.Flags().BoolP("help", "h", false, "显示帮助信息")
	}
}

var RootCmd = cobra.Command{
	Use: "",
	Run: func(cmd *cobra.Command, args []string) {
		global.Init()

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
