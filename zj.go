
package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {
	fmt.Println("=== 简易聊天程序 ===")
	fmt.Println("1. 创建聊天室 (服务器)")
	fmt.Println("2. 加入聊天室 (客户端)")
	fmt.Print("请选择 (1/2): ")

	var choice string
	fmt.Scanln(&choice)

	if choice == "1" {
		startServer()
	} else if choice == "2" {
		startClient()
	} else {
		fmt.Println("无效选择")
	}
}

func startServer() {
	fmt.Print("请输入监听端口 (如 8888): ")
	var port string
	fmt.Scanln(&port)

	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Printf("监听失败: %v\n", err)
		return
	}
	defer ln.Close()

	fmt.Printf("服务器已启动，监听端口 %s\n", port)
	fmt.Println("等待客户端连接...")

	conn, err := ln.Accept()
	if err != nil {
		fmt.Printf("连接失败: %v\n", err)
		return
	}
	defer conn.Close()

	fmt.Println("客户端已连接！开始聊天 (输入exit退出)")

	go func() {
		reader := bufio.NewReader(os.Stdin)
		for {
			fmt.Print("我: ")
			text, _ := reader.ReadString('\n')
			text = strings.TrimSpace(text)
			if text == "exit" {
				fmt.Println("聊天结束")
				os.Exit(0)
			}
			if text != "" {
				conn.Write([]byte(text + "\n"))
			}
		}
	}()

	reader := bufio.NewReader(conn)
	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("连接断开: %v\n", err)
			break
		}
		fmt.Printf("对方: %s", msg)
	}
}

func startClient() {
	fmt.Print("请输入服务器地址 (如 localhost:8888): ")
	var addr string
	fmt.Scanln(&addr)

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		fmt.Printf("连接失败: %v\n", err)
		return
	}
	defer conn.Close()

	fmt.Println("连接成功！开始聊天 (输入exit退出)")

	go func() {
		reader := bufio.NewReader(os.Stdin)
		for {
			fmt.Print("我: ")
			text, _ := reader.ReadString('\n')
			text = strings.TrimSpace(text)
			if text == "exit" {
				fmt.Println("聊天结束")
				os.Exit(0)
			}
			if text != "" {
				conn.Write([]byte(text + "\n"))
			}
		}
	}()

	reader := bufio.NewReader(conn)
	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("连接断开: %v\n", err)
			break
		}
		fmt.Printf("对方: %s", msg)
	}
}