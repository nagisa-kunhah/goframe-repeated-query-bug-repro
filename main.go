package main

import (
	"fmt"

	repro "example.com/gf-bug-re-prod/proto"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

type plainListNamesReq struct {
	Names []string `json:"names"`
}

func main() {
	s := g.Server()
	s.SetAddr(":8000")
	s.SetDumpRouterMap(false)

	s.Group("/", func(group *ghttp.RouterGroup) {
		group.GET("/names", func(r *ghttp.Request) {
			var req repro.ListNamesReq
			if err := r.Parse(&req); err != nil {
				r.Response.WriteStatusExit(500, err.Error())
				return
			}

			res := repro.ListNamesRes{
				ParsedNames:   req.Names,
				RawQueryNames: append([]string(nil), r.Request.URL.Query()["names"]...),
				GetQueryValue: r.GetQuery("names").String(),
			}

			r.Response.WriteJsonExit(g.Map{
				"parsedNames":   res.ParsedNames,
				"rawQueryNames": res.RawQueryNames,
				"getQueryValue": res.GetQueryValue,
				"url":           r.Request.URL.String(),
			})
		})

		group.GET("/names-plain", func(r *ghttp.Request) {
			var req plainListNamesReq
			if err := r.Parse(&req); err != nil {
				r.Response.WriteStatusExit(500, err.Error())
				return
			}

			r.Response.WriteJsonExit(g.Map{
				"parsedNames":   req.Names,
				"rawQueryNames": append([]string(nil), r.Request.URL.Query()["names"]...),
				"getQueryValue": r.GetQuery("names").String(),
				"url":           r.Request.URL.String(),
			})
		})
	})

	fmt.Println("listening on http://127.0.0.1:8000/names?names=a&names=b")
	s.Run()
}
