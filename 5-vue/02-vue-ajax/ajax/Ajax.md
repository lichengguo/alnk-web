### Ajax
```text
AJAX = Asynchronous JavaScript and XML（异步的 JavaScript 和 XML）。
AJAX 不是新的编程语言，而是一种使用现有标准的新方法。
AJAX 最大的优点是在不重新加载整个页面的情况下，可以与服务器交换数据并更新部分网页内容。
AJAX 不需要任何浏览器插件，但需要用户允许JavaScript在浏览器上执行。

什么是 AJAX ？
AJAX = 异步 JavaScript 和 XML。
AJAX 是一种用于创建快速动态网页的技术。
通过在后台与服务器进行少量数据交换，AJAX 可以使网页实现异步更新。这意味着可以在不重新加载整个网页的情况下，对网页的某部分进行更新。
传统的网页（不使用 AJAX）如果需要更新内容，必需重载整个网页面。
有很多使用 AJAX 的应用程序案例：新浪微博、Google 地图、开心网等等。
```



目前为止，能想服务器发送请求的方式有哪些？

1. 浏览器URL栏，输入URL，回车；

2. form表单；

3. 超链接标签a；

4. Ajax今日内容。

   Ajax请求流程：

![1553044791643](assert/1553044791643.png)

![1111](assert/1111.png)



![1553048097185](assert/1553048097185.png)



form 表单使用注意事项：

1. input标签 type指定为file；
2. form标签属性指定为 enctype="multipart/form-data"；

视图注意事项：

1. 获取文件对象用request.FILES.get(filename) ；
2. request.post,只能获取文件名称。



Ajax上传文件

从input标签获取文件对象图

![1553055192684](assert/1553055192684.png)

Ajax请求注意事项：

1. 先创建 new FormData() 对象（容器）；

2. 前端获取文件对象（参考上图）$(".file_name")[0].files[0]；

3. Ajax配置；

   ```js
   processData: false,  // 告诉jQuery不要去处理发送的数据
   contentType: false,  // 告诉jQuery不要去设置Content-Type请求头
   ```



 1. 基于Ajax实现用户登录

    ![1553056270680](assert/1553056270680.png)

 2. 基于Ajax实现图书的删除。







