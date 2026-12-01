# 发现

- 上轮完整迭代已完成，本轮继续原工作区。既有未提交修改仍需保留。
- web/production-guide.js 的 installExpeditionUI 维护私有 zone，主页面却维护 combatZone，两处状态不相通。
- 安装器只监听历练导航/区域点击；主页面点击怪物时调用通用 renderView，立即覆盖历练区域界面。图鉴来源 jumpToRecipe 也未调用安装器。
- draw 只在点击时运行，区域胜场和首领状态缺少每秒更新入口。
- renderNav/renderBag等每次轮询直接替换DOM，仍可能移除键盘焦点；上一轮仅图鉴与入门引导使用了原始HTML缓存。
