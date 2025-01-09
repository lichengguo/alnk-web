<template>
    <div id="Header" class="header">
      <p>深圳的天气情况： {{weather_info}}</p>
    </div>
</template>

<script>
  export default {
    name:"Header", // 组件名称，用于以后路由跳转
    props:["num"],
    data(){      // 当前组件中需要使用的数据
      return {
        weather_info:"",
      }
    },
    // 钩子方法，在页面中vue挂在data数据以后，自动执行
    created() {
      // 使用axios发送请求获取数据
      this.$axios.get("http://wthrcdn.etouch.cn/weather_mini?city=深圳").then(response=>{
        console.log(response.data);
        console.log(response.data.data.ganmao);
        this.weather_info = response.data.data.ganmao;
      }).catch(error=>{

      });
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

