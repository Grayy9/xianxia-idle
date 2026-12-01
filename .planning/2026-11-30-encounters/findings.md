# Findings

- 当前山海行每局五境，前三选祝福只在过境发生，途中缺少探索决策。
- `settleExpedition` 把非fighting/choice视作终局；加入encounter必须同步活跃阶段和结算判定，避免误结算和养成解锁。
- 旧档新字段可省略。输入继续走既有序号、时钟和Store事务。
- Web基线123项；原正式存档及exe不用于测试。使用独立JSON与Chrome CDP。
- 审查发现click处理器直接跳过data-pad，导致原生按钮Enter/Space的detail=0点击失效。仅为启用的interact补单次press/release；pointer保持原路径。真实处理器回归先失败再通过，独立复核确认关闭。
- 浏览器初次长流程在第二境tick167后停止推进；重跑记录阶段/焦点/连接状态，并关闭headless后台节流。键盘验收另发现CDP缺少Enter字符文本，只产生keydown/keyup无click；补text后真实按钮原生click出现。均属测试执行问题，最终全新角色约40秒五境通过。
- 手机商店采用面板内滚动，390/320宽无页面溢出；真实touchMove可滚动，触控“遇”可打开灵泉。前三境依次cache/shop/spring，第四境spring；五境后78灵蕴与全部击杀/消费账一致。
- 新增旧JSON移除全部奇遇字段后穿越下一境、守卫真实击杀JSON重载仅18灵蕴、具体选择保存期间blur保持暂停回归，均通过。新Web基线128。
