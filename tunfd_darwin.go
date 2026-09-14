//go:build darwin

package mihomelib

// applyTunDefaults 设置「外部 fd 模式」下的 tun 默认值 —— darwin / iOS 版本。
//
// iOS：fd 来自 NetworkExtension 的 packetFlow，路由由扩展的
// setTunnelNetworkSettings 下发（含 0.0.0.0/0），因此同样不能 auto-route。
//
// 但 **必须打开 auto-detect-interface**：扩展进程自己的出站流量（也就是内核
// 拨号到代理服务器的那条连接）同样会命中它自己下发的默认路由 → 被自己的隧道
// 抓回来 → 自环。mihomo 的 cDialerInterfaceFinder 正是为此存在：开启后它会
// 探测「到目标地址的物理默认接口」并把出站 socket 绑到该接口（探测到自己 tun
// 时会退化为 unspecified 再试，全失败则返回 <invalid> 以避免回环）。
// 关掉它 = 没有防回环机制 = 连不上（Android 因为 VpnService 的进程排除不需要它）。
func applyTunDefaults(tun map[string]interface{}) {
	tun["auto-route"] = false
	tun["auto-detect-interface"] = true
}
