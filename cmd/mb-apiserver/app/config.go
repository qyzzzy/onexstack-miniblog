// Copyright 2025 qinyun <qinyun_77@163.com>. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file. The original repo for
// this file is https://github.com/qyzzzy/onexstack/miniblog. The professional
// version of this repository is https://github.com/qyzzzy/onexstack-miniblog.git.

package app

import (
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"log"
	"os"
	"path/filepath"
	"strings"
)

const (
	// defaultHomeDir 定义放置 miniblog 服务配置的默认目录.
	defaultHomeDir = ".miniblog"

	// defaultConfigName 指定 miniblog 服务的默认配置文件名.
	defaultConfigName = "mb-apiserver.yaml"
)

// onInitialize 初始化配置文件加载逻辑
// 该函数根据配置文件路径设置 viper 配置，如果未指定配置文件则从默认目录搜索配置文件
// 同时设置环境变量前缀和读取配置文件
func onInitialize() {
	if configFile != "" {
		viper.SetConfigFile(configFile)
	} else {
		// 添加配置文件搜索路径
		for _, dir := range searchDirs() {
			viper.AddConfigPath(dir)
		}
		viper.SetConfigType("yaml")
		viper.SetConfigName(defaultConfigName)

	}
	setupEnvironmentVariables()
	if err := viper.ReadInConfig(); err != nil {
		log.Printf("Failed to read viper configuration file, err:v%", err)
	}
	log.Printf("Using config file: %s", viper.ConfigFileUsed())
}

// setupEnvironmentVariables 配置 viper 环境变量处理
// 设置环境变量前缀为 MINIBLOG，并配置环境变量 key 的分隔符替换规则
func setupEnvironmentVariables() {
	// 允许 viper 自动匹配环境变量
	viper.AutomaticEnv()
	// 设置环境变量前缀
	viper.SetEnvPrefix("MINIBLOG")
	// 替换环境变量 key 中的分隔符 '.' 和 '-' 为 '_'
	replacer := strings.NewReplacer(".", "_", "-", "_")
	viper.SetEnvKeyReplacer(replacer)
}

// searchDirs 返回配置文件搜索目录列表
// 包括用户主目录下的默认配置目录和当前目录
// 返回值: 配置文件搜索目录切片
func searchDirs() []string {
	homeDir, err := os.UserHomeDir()
	cobra.CheckErr(err)
	return []string{filepath.Join(homeDir, defaultHomeDir), "."}

}

// filePath 返回默认配置文件的完整路径
// 返回值: 配置文件路径字符串
func filePath() string {
	home, err := os.UserHomeDir()
	cobra.CheckErr(err)
	return filepath.Join(home, defaultHomeDir, defaultConfigName)

}
