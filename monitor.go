package main


import (
"fmt"
"time"
"gopkg.in/yaml.v2"
"io/ioutil"
"log"
)


type Config struct {
NodeEndpoint string `yaml:"node_endpoint"`
PollInterval int `yaml:"poll_interval_seconds"`
}


func main(){
b, err := ioutil.ReadFile("config.yaml")
if err != nil { log.Fatal(err) }
var cfg Config
if err := yaml.Unmarshal(b, &cfg); err != nil { log.Fatal(err) }


fmt.Println("Starting LN monitor agains
