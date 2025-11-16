package data

import (
	"context"
	"log"

	"github.com/MISTRYUSER/truck-monitor-api/internal/data/ent"
	_ "github.com/go-sql-driver/mysql"
)

type Data struct {
	db *ent.Client
}

//NewData 是 data 的构造函数
func NewData() (*Data,func(),error){
	//DSN -> Data Source Name
	dsn := "root:1228323712@tcp(127.0.0.1:3306)/truck_monitor?parseTime=true"

	client, err := ent.Open("mysql",dsn)
	if err != nil{
		log.Fatal("failed opening connection to mysql : %v",err)
	}
	//检测 users 是否存在 不存在就创建他
	if err := client.Schema.Create(context.Background()); err != nil{
		log.Fatalf("faild creating schema resource: %v",err)
	}
	//返回 Data 实例和关闭函数
	d := &Data{

		db: client,
	}
	//clean up 函数 当 main.go 退出的时候 优雅关闭数据库链接
	cleanup := func(){
		if err := client.Close(); err != nil{
			log.Printf("failed closing data client: %v",err)
		}
	}
	return d,cleanup,nil
}
