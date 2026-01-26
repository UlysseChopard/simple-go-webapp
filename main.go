package main

import (
	"log"

	"github.com/UlysseChopard/simple-go-webapp/server"
	"github.com/UlysseChopard/simple-go-webapp/todos"
	"github.com/cvilsmeier/sqinn-go/v2"
)

func main() {
	sq := sqinn.MustLaunch(sqinn.Options{
		Db: ":memory:",
	})
	defer sq.Close()
	sq.MustExecSql("CREATE TABLE todos (id INTEGER PRIMARY KEY NOT NULL, title TEXT, completed INTEGER)")
	defer sq.MustExecSql("DROP TABLE todos")
	s := server.New(":8080", sq)
	s.Register(todos.Routes)
	if err := s.Run(); err != nil {
		log.Fatal("%v\n", err)
	}
}
