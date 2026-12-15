package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"gisify.com/json_server/config"
	"gisify.com/json_server/utils"
	"github.com/gofiber/fiber/v2"
)

func MakeRoute(g fiber.Router, r config.Route) error {
	m := strings.ToUpper(r.Method)

	var data  map[string]any

	// if the json file exist
	jsonFile := r.Response.Data
	if _, err := os.Stat(jsonFile); err != nil {
		fmt.Println("error: file not exists ", jsonFile)
		return err
	}

	// read json file
	content, err := os.ReadFile(jsonFile)
	if err != nil {
		fmt.Println("error: file read fail ", jsonFile)
		return err
	}

	// parse json to go map
	err = json.Unmarshal(content, &data)
	if err != nil {
		fmt.Println("error: file not json ", jsonFile)
		return err
	}

	switch m {
	case fiber.MethodGet:
		g.Get(r.Url, func (c *fiber.Ctx) error {
			return c.Status(r.Response.Code).JSON(data)
		}).Name(r.Name)
		g.Get("/401", func (c *fiber.Ctx) error {
			return c.Status(401).SendString("未认证")
		}).Name(r.Name)
	default:
		return fmt.Errorf("error: method not allowed %s", m)
	}

	return  nil
}


func main() {
	utils.Copyright("gisify® server")

	serverConfig := config.Setting.Server
	routeConfigs := config.Setting.Routes

	S := utils.NewHTTPServer()
	g := S.Group(serverConfig.BaseUrl)

	for _, c:= range routeConfigs {
		MakeRoute(g, c)
	}

	// routes, _ := json.MarshalIndent(S.GetRoutes(true), "", " ")
	// fmt.Print(string(routes))

	service_addr := serverConfig.Host + ":" + serverConfig.Port

	fmt.Println("gisify json server listen on: " + service_addr)

	log.Fatal(S.Listen(service_addr))
}