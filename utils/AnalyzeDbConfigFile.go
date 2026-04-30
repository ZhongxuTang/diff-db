package utils

import (
	"bytes"
	"io"
	"log"
	"net/url"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

type DbSourceInfo struct {
	InfoComplete bool
	Host         string
	Port         string
	Database     string
	User         string
	Password     string
}

func AnalyzeConfigFie(filePath string) DbSourceInfo {
	log.Println("---------------- Analyze the configuration file ----------------")
	fileByte, _ := os.ReadFile(filePath)
	urlStr := analyzeYamlFile(fileByte, "spring", "datasource", "dynamic", "datasource", "master", "url")
	if urlStr != "" {
		connStrArray := strings.SplitN(urlStr, ":", 2)
		urlParse, _ := url.Parse(connStrArray[1])
		for k, v := range urlParse.Query() {
			log.Println(k, v[0])
		}

		username := analyzeYamlFile(fileByte, "spring", "datasource", "dynamic", "datasource", "master", "username")
		password := analyzeYamlFile(fileByte, "spring", "datasource", "dynamic", "datasource", "master", "password")

		return DbSourceInfo{
			InfoComplete: true,
			Host:         urlParse.Hostname(),
			Port:         urlParse.Port(),
			Database:     strings.Replace(urlParse.Path, "/", "", 1),
			User:         username,
			Password:     password,
		}
	}
	return DbSourceInfo{}
}

func analyzeYamlFile(fileByte []byte, path ...string) string {
	if fileByte == nil || len(fileByte) <= 0 {
		return ""
	}
	decoderValue := yaml.NewDecoder(bytes.NewReader(fileByte))
	for {
		var node yaml.Node
		err := decoderValue.Decode(&node)
		if err == nil {
			n := getMapValueByPath(&node, path)
			if n == nil {
				continue
			} else {
				log.Println(n.Value)
				return n.Value
			}
		} else if err == io.EOF {
			log.Println("File parsing completed")
			break
		} else {
			log.Fatal("yaml parse error", err)
		}
	}
	return ""
}

func getMapValueByPath(node *yaml.Node, path []string) *yaml.Node {
	if node == nil {
		return nil
	}
	if node.Kind == yaml.DocumentNode && len(node.Content) > 0 {
		node = node.Content[0]
	}
	curNode := node
	for _, p := range path {
		switch curNode.Kind {
		case yaml.MappingNode:
			var nextNode *yaml.Node
			for i := 0; i < len(curNode.Content); i += 2 {
				if curNode.Content[i].Value == p {
					nextNode = curNode.Content[i+1]
					break
				}
			}
			if nextNode == nil {
				return nil
			}
			curNode = nextNode
		case yaml.SequenceNode:
			idx, err := strconv.Atoi(p)
			if err != nil || idx < 0 || idx >= len(curNode.Content) {
				return nil
			}
			curNode = curNode.Content[idx]
		default:
			return nil
		}
	}
	return curNode
}
