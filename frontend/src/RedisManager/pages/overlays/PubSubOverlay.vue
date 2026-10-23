<template>
    <OverlayPanel title="发布订阅" icon="md-radio" desc="订阅频道消息并将内容发布到指定频道" @close="$emit('close')">
        <div class="rdm-pubsub">
            <div class="rdm-pubsub__bar">
                <div class="field">
                    <span class="field__label">已订阅频道</span>
                    <Select :value="selectedChannel" placeholder="选择已订阅频道" :disabled="customChannel !== ''"
                        @on-change="(val) => $emit('update:selectedChannel', val)">
                        <Option v-for="(item, index) in channels" :key="'channel_' + index" :label="item" :value="item"></Option>
                    </Select>
                </div>
                <div class="field field--channel">
                    <span class="field__label">自定义频道</span>
                    <Input :value="customChannel" placeholder="优先于左侧选择"
                        @on-change="(val) => $emit('update:customChannel', val)" />
                </div>
                <div class="field field--msg">
                    <span class="field__label">消息内容</span>
                    <Input :value="msg" :name="inputName" placeholder="输入要发布的消息，回车发送"
                        @on-change="(val) => $emit('update:msg', val)" @keyup.enter.native="$emit('send')" />
                </div>
                <Button type="primary" icon="md-send" @click="$emit('send')">发布</Button>
            </div>
            <ul class="rdm-pubsub__log">
                <li v-for="(item, index) in messages" :key="index">{{ item }}</li>
                <li v-if="messages.length === 0" class="is-empty">暂无消息，等待订阅频道推送...</li>
            </ul>
        </div>
    </OverlayPanel>
</template>

<script>
import OverlayPanel from './OverlayPanel'

export default {
    name: 'PubSubOverlay',
    components: { OverlayPanel },
    props: {
        channels: { type: Array, default: () => [] },
        selectedChannel: { type: String, default: '' },
        customChannel: { type: String, default: '' },
        msg: { type: String, default: '' },
        messages: { type: Array, default: () => [] },
        inputName: { type: String, default: '' }
    }
}
</script>

<style lang="less">
@import '../../theme.less';
@import './PubSubOverlay.vue.style';
</style>
