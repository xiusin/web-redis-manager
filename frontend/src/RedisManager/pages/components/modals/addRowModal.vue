<template>
  <Modal v-model="addRowModal" width="440">
    <div slot="header" class="rdm-modal-title">
      <Icon type="md-add" /> 插入一行
      <small>{{ rowValue.key }}</small>
    </div>
    <div>
      <Input v-model="rowValue.newRowKey" style="margin-bottom: 8px" v-if="rowValue.data.type === 'hash'"
             placeholder="请输入新 key"></Input>
      <Input v-model="rowValue.newRowKey" style="margin-bottom: 8px" v-if="rowValue.data.type === 'zset'"
             placeholder="请输入分值"></Input>
      <Input v-model="rowValue.newRowValue" type="textarea" :autosize="{ minRows: 4, maxRows: 8 }"
             placeholder="请输入数据"></Input>
    </div>
    <div slot="footer" class="rdm-modal-footer">
      <Button @click="addRowModal = false">取消</Button>
      <Button type="primary" @click="updateValue(rowValue.key, rowValue, 'addrow')">确定</Button>
    </div>
  </Modal>
</template>

<script>
export default {
  name: 'AddRowModal',
  props: {
    newValue: {
      type: Object,
      default: () => {}
    },
    rowValue: {
      type: Object,
      default: () => {}
    }
  },
  data() {
    return {
      addRowModal: true
    }
  },
  watch: {
    addRowModal(newVal) {
      this.$emit('update:addRowModal', newVal)
    }
  }
}
</script>
