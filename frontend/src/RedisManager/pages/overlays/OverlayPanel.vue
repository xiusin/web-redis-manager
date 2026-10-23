<template>
    <div class="rdm-overlay">
        <div class="rdm-overlay__head">
            <span class="title"><Icon :type="icon" /> {{ title }}</span>
            <span class="desc">{{ desc }}</span>
            <span class="spacer"></span>
            <Button size="small" icon="md-close" @click="$emit('close')">关闭</Button>
        </div>
        <div class="rdm-overlay__body">
            <slot></slot>
        </div>
    </div>
</template>

<script>
export default {
    name: 'OverlayPanel',
    props: {
        title: { type: String, required: true },
        desc: { type: String, default: '' },
        icon: { type: String, default: 'md-pulse' }
    }
}
</script>
