package main

import (
	"log"

	"github.com/MISTRYUSER/truck-monitor-api/internal/data"
	"github.com/MISTRYUSER/truck-monitor-api/internal/server"
)
func main(){
	//启动 go server
	d,cleanup,err := data.NewData()
	if err != nil{
		log.Fatalf("Failed to initalize data: %v",err)
	}
	defer cleanup()


	srv := server.NewServer(d)

	//未来加载配置 config.Load()

	//未来初始化数据库  data.InitDB()

	log.Println("Start CheYa server On: 8080")

	if err := srv.Run(":8081"); err != nil{
		log.Fatalf("Failed to run server: %v",err)
	}

}