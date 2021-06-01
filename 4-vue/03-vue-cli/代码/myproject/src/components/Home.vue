<template>
  <div id="Home">
    <Header/>
    <div class="main">
      <p>加减数字的功能</p>
      <div class="box">
        <button @click="num++">+</button>
        <input type="text" v-model="num">
        <button @click="num--">-</button>
      </div>
      <Menu :mynum="num" title="home里面写的数据" />
    </div>
    <div class="footer">
      页面脚步内容
    </div>
  </div>
</template>

<script>
  import Header from "./common/Header"
  import Menu from "./HomeSon/Menu"

  export default {
    name:"Home", // 组件名称，用于以后路由跳转
    data(){      // 当前组件中需要使用的数据
      return {
        num:0,
      }
    },
    components:{
      Header,
      Menu,
    }
  }
</script>

// scoped 表示当前style的样式只作用于当前组件的template代码中，其他地方不会被影响
<style scoped>
  .header{
    height: 100px;
    line-height: 100px;
    background-color: #eee;
    text-align: center;
  }
</style>
