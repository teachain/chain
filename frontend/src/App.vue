<script setup>
// 中文语言包通过 el-config-provider 提供给按需加载的 Element Plus 组件
import zhCn from 'element-plus/es/locale/lang/zh-cn'
</script>

<template>
  <el-config-provider :locale="zhCn">
    <RouterView />
  </el-config-provider>
</template>
