package config

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"

	"gopkg.in/yaml.v2"
)

var Setting = Config{}

type Config struct {
	Server struct {
		Host string `yaml:"host"`
		Port string `yaml:"port"`
		BaseUrl string `yaml:"baseUrl"`
	}
	Routes []Route `yaml:"routes"`
}

type Route struct {
	Name string `yaml:"name"`
	Url string `yaml:"url"`
	Method string `yaml:"method"`

	Response Response `yaml:"response"`

	// Response struct {
	// 	Success []Response `yaml:"success"`
	// 	Failure []Response `yaml:"faliure"`
	// } `yaml:"response"`
}

type Response struct {
	Code int `yaml:"code"`
	Data string `yaml:"data"`
}

// 获取配置文件的默认路径
func getDefaultConfigPath() string {
	// 判断执行路径是否为临时路径从而决定如何获取路径
	dir := getPathWenBuild()
	tmpDir, _ := filepath.EvalSymlinks(os.TempDir())
	if strings.Contains(dir, tmpDir) {
		p := getPathWhenRun()
		p = filepath.Join(p, "../") // 实际本文件的所在目录 需对齐到main.go的目录下
		return p
	}
	return dir
}

func getPathWenBuild() string {
	// 获取可执行程序的路径
	exePath, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	res, _ := filepath.EvalSymlinks(filepath.Dir(exePath))
	return res
}

func getPathWhenRun() string {
	// 获取go run的临时路径
	// 这个路径是config.go的文件路径 需要根据项目目录再往上找
	var abPath string
	_, filename, _, ok := runtime.Caller(0)
	if ok {
		abPath = path.Dir(filename)
	}
	return abPath
}


func init() {
	// 获取配置文件路径
	// 默认路径
	configFilePath := getDefaultConfigPath()

	// 运行参数
	// 获取当前运行的目录 若配置文件目录为空 则指定默认目录为当前运行目录
	// 配置文件为配置文件目录下的特定文件 gisify.config
	flag.StringVar(&configFilePath, "config_path", configFilePath, "配置文件目录")
	flag.Parse()

	configFile := filepath.Join(configFilePath, "gisify_json_server.yaml")
	fmt.Println("配置文件 -> ", configFile)
	
	// 读取配置
	yamlFile, err := os.ReadFile(configFile)
	if err != nil {
		log.Fatalf("配置文件读取失败: %v", err)
	}
	err = yaml.Unmarshal(yamlFile, &Setting)
	if err != nil {
		log.Fatalf("配置文件解析失败: %v", err)
	}
}