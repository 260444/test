package main

import (
	"fmt"
	"github.com/260444/myutils/core"
	"github.com/260444/myutils/flags"
	"test/conf"
	"test/global"
)

func main() {
	flags.Parse()
	global.Config = core.ReadConf()
	conf.InitLogrus()
	global.DB = conf.InitDB()
	fmt.Println(global.DB)
}
