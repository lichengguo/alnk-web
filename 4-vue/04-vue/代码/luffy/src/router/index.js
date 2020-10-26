import Vue from 'vue'
import Router from 'vue-router'
import Home from '../components/Home'


Vue.use(Router)

export default new Router({
  mode: "history",
  routes: [
    {
      // 路由别名
      name:"Home",
      // 路由地址
      path: "/",
      // 组件类名
      component: Home,
    },
  ]
})
