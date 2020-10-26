import Vue from "vue"
import Router from "vue-router"

// 后面这里引入可以被用户访问的页面组件
import Home from "../components/Home"
import Courses from "../components/Courses"

Vue.use(Router)

export default new Router({
  // 设置路由模式为'history'，去掉默认的 #
  mode: "history",
  routes:[
    // 路由表
    {
      // 路由别名
      name:"Home",
      // 路由地址
      path:"/",
      // component 组件类名
      component:Home,
    },
    {
      // 路由别名
      name:"Home",
      // 路由地址
      path:"/home",
      // component 组件类名
      component:Home,
    },
    {
      path: "/courses",
      name: "Courses",
      component:Courses,
    },
  ]
})
