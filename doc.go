// Package quorumledger 实现多副本法定人数记账。
//
// 写入路径在收集到 W 个副本确认前保持 pending（半提交），
// 读一致性可选仅见已提交或包含半提交。副本通过 Pull/Push 同步缺口。
//
// 能力概览：
//   - Append：提交写入并等待法定人数确认
//   - Read：按一致性级别读取键值
//   - RegisterReplica / SyncFrom：副本注册与追赶同步
//   - Snapshot / Restore：状态导出与恢复
package quorumledger
