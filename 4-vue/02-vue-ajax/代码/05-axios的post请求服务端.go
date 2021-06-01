package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)

type userInfo struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func login(w http.ResponseWriter, r *http.Request) {
	var u userInfo

	defer r.Body.Close() //关闭连接

	// 解决跨域
	w.Header().Set("Access-Control-Allow-Origin", "*")             // 允许访问所有域
	w.Header().Add("Access-Control-Allow-Headers", "Content-Type") // header的类型

	if r.Method == "POST" {
		// 获取客户端传过来的json数据
		b, err := ioutil.ReadAll(r.Body)
		if err != nil {
			fmt.Println("读取数据报错了哦", err)
			return
		}

		// 通过内置的json包转换成对应的结构体
		_ = json.Unmarshal(b, &u)

		//
		if u.Username == "tom" && u.Password == "123" {
			//返回数据给客户端
			w.Write([]byte("登录成功"))
		} else {
			w.Write([]byte("登录失败"))
		}
	}
}

func main() {
	http.HandleFunc("/login/", login)
	http.ListenAndServe("0.0.0.0:8080", nil)
}
