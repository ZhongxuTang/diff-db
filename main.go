package main

import (
	"flag"
	"log"

	"github.com/ZhongxuTang/diff-db/config"
	"github.com/ZhongxuTang/diff-db/diff"
	"github.com/ZhongxuTang/diff-db/utils"
)

func main() {
	log.SetFlags(0)
	flag.Parse()
	args := flag.Args()
	if len(args) < 2 {
		log.Fatal("Usage: diff-db xxx xxx")
	}
	for _, arg := range args {
		configInfo := utils.AnalyzeConfigFie(arg)
		config.InitMysql(configInfo.User + ":" + configInfo.Password + "@tcp(" + configInfo.Host + ":" + configInfo.Port + ")/" + configInfo.Database)
	}
	if len(config.DBArray) < 2 {
		log.Println("No valid database connection information obtained")
		return
	}
	diff.TablesDiff()
}
