# 调查

- realm.Command在处理命令前Advance；队列头可能已进入当前行动，导致相同index指向另一个待执行任务。
- queue_remove和queue_move没有快照检查；queue_update已有expected_job但不能区分重复相同任务及保护排序目标。
- 前端队列按钮每秒重新赋innerHTML，易丢失键盘焦点；editQueue从点击时p.queue读取而非按钮所见快照。
- 采用可选expected_queue请求字段：只在本轮三个操作中比较完整Job序列，保留旧客户端无快照请求兼容，不改角色存档结构。每个按钮携带实际渲染的队列快照，避免点击时再取新状态造成误操作。
- 世界Store失败命令使用克隆事务返回false，不保存失败时的Advance；后续World将按同一确定性时钟正常推进，因此需验证拒绝操作后不重复领取或丢失任务。
- 本轮沿用systematic-debugging/TDD/verification-before-completion及karpathy-guidelines，控制改动范围。
- 最终保护比较完整Job序列，ExpectedQueue仅位于请求Cmd；存档未变。省略/null兼容旧客户端，显式空数组参与比较。旧接口风险保留在兼容边界，新页面始终发送快照。
- 独立审阅无实际缺陷。Go全量/vet/build、61项Node测试与UI规则通过；浏览器真实自然推进与过期编辑回归通过，390px无溢出，运行异常0。
