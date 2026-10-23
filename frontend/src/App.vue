<style lang="less" rel="stylesheet/less">
@import './RedisManager/rdm.less';

html,
body {
  height: 100%;
  width: 100%;
  margin: 0;
  padding: 0;
}

body {
  height: 100%;
  width: 100%;
  margin: 0;
  padding: 0;
  overflow: hidden;
  cursor: default;
  user-select: none;
  color: @ink-700;
  background: @app-bg;
  font-family: @font-sans;
  font-size: 13px;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
}

#app {
  height: 100%;
}

::-webkit-scrollbar {
  width: 8px;
  height: 8px;
}

::-webkit-scrollbar-track {
  background: transparent;
}

::-webkit-scrollbar-thumb {
  background: @ink-200;
  border-radius: 8px;
  border: 2px solid transparent;
  background-clip: content-box;
}

::-webkit-scrollbar-thumb:hover {
  background: @ink-300;
  background-clip: content-box;
}
</style>

<template>
  <router-view></router-view>
</template>

<script>
export default {
  name: 'App'
}
</script>
