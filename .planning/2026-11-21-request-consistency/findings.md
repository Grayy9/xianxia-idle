# 根因与约束

- 继承上一轮审阅指出的refresh在途响应竞态。当前refresh在请求前检查busy，请求返回后直接world赋值；晚到GET可覆盖command结果，晚到401可隐藏游戏，晚到500可覆盖操作成功提示。
- 每秒定时与visibilitychange均调用refresh，缺少在途合并，慢网络下可有多个GET。
- command自身用busy防重复提交；POST执行不能自动重试或中断，避免购买/生产重复执行。
- 单请求合并需要超时释放，否则一个悬挂GET会阻塞后续更新；拟用10秒刷新超时，操作开始时主动取消旧GET，同时用版本/请求身份校验屏蔽已排队回调。
- create成功后也需废弃仍在途的未登录GET，避免旧401遮盖新角色；不改创建协议。
- 现有Node VM能执行真实request/refresh/command，可在fetch边界控制先后；浏览器需额外验证AbortController及原生fetch真实行为。
- 实现采用有效请求对象身份作为失效守卫，无需另设数值版本。command/创建成功均先清空旧身份再abort；旧finally比较身份后才释放占位。
- 最终真实浏览器延迟代理PASS：world GET7次，实际操作POST1次；完成完整10秒超时和自动恢复、HTTP503恢复、旧登录GET取消与生产完成；390px无溢出，异常0。代理与Chrome测试进程已关闭。
- 仙市双角色浏览器完整回归PASS，资源/灵石守恒、输入与焦点保留。53项Node测试和UI规则、Go全量/vet/build通过，独立审阅无本轮问题。
