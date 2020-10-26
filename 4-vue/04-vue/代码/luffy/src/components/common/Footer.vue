<template>
  <div class="footer">
    <a-row class="content">
      <a-col :span="4"><a href="#">关于我们</a></a-col>
      <a-col :span="4"><a href="#">联系我们</a></a-col>
      <a-col :span="4"><a href="#">商务合作</a></a-col>
      <a-col :span="4"><a href="#">帮助中心</a></a-col>
      <a-col :span="4"><a href="#">意见反馈</a></a-col>
      <a-col :span="4"><a href="#">新手指南</a></a-col>
    </a-row>
    <a-row>
      <a-col :span="24"><p class="copyright">Copyright © luffycity.com版权所有 | 京ICP备17072161号-1</p></a-col>
    </a-row>
  </div>
</template>

<script>
  export default {
    name: "Footer"
  }
</script>

<style scoped>
  .footer {
    width: 100%;
    height: 128px;
    background: gray;
  }

  .content {
    align-items: center;
    padding: 0 200px;
    padding-bottom: 15px;
    width: 100%;
    /*margin-top: 5px;*/
  }

  .footer a {
    color: #fff;
    font-size: 14px;
  }

  .copyright {
    text-align: center;
    color: #fff;
    font-size: 14px;
  }
</style>
