<template>
  <div class="serverInfo">
    <Collapse :value="defaultPanels">
      <Panel v-for="(value, key) in serverInfo" :key="key" :name="key">
        {{ key }}
        <pre slot="content">{{ value }}</pre>
      </Panel>
    </Collapse>
  </div>
</template>

<script>
export default {
  name: 'ServerInfo',
  props: {
    serverInfo: {
      type: Object,
      default: () => ({})
    }
  },
  computed: {
    // 默认展开第一个分组, 其它折叠, 避免一屏塞满 INFO 原文
    defaultPanels() {
      const keys = Object.keys(this.serverInfo || {})
      return keys.length ? [keys[0]] : []
    }
  }
}
</script>
