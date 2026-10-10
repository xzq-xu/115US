package main

import (
	"encoding/hex"
	"testing"

	"dfolan/internal/game/wire"
	"dfolan/internal/legion"
)

// TestEvildomDispatchReleasesOtherLegionEnter 钉住 2026-10-11 实机事故：
//
// **军团家族共用 CMD2045（ENTER_DUNGEON）这一个信封**，而 dispatchEvildom 排在
// dispatchLegion 之前。断前它只对 CMD2043 有「内容号必须是次元回廊 0x0d」的门，
// CMD2045 分支**没有 `isDimCloister()` 门** ⇒ 末世录（频道 119）的进图确认帧
// 被次元回廊接走，加载了"第 1 界"。
//
// 实机日志（会话 `roles_persist_*_20261011_014829_293805_next37`）：
//
//	apocalypse_party_probe             id=12   ch=119  ← 末世录建队（正常）
//	dim_cloister_start_foreign_content id=2043 ch=119  ← CMD2043 内容号不符，正确放行
//	dim_cloister_stage_loaded          id=2045 ch=119  ← 但 CMD2045 被接走了 ❌
//
// 本测试用同一条通道类型（119）与一份客户端 CMD2045 形态的载荷调用派发器：
// 次元回廊身份不成立时必须**放行**（dispatchNext），不得接管。
func TestEvildomDispatchReleasesOtherLegionEnter(t *testing.T) {
	// 客户端 CMD2045 形态：信封 + 队伍类型字节 + 关卡号（次元回廊判据只看身份，不看这串）。
	payload, err := hex.DecodeString("6600010000000000000000")
	if err != nil {
		t.Fatal(err)
	}
	frame := &clientRequest{
		frame:     wire.Frame{Type: 1, ID: legion.CmdEnterDungeon},
		plaintext: payload,
		verified:  true,
	}

	// ① 非次元回廊频道（119 = 末世录）⇒ 必须放行。
	client := &gameConnection{
		bootstrapped: true,
		worldState:   &worldSession{channelType: 119},
	}
	if got := client.dispatchEvildom(frame); got != dispatchNext {
		t.Fatalf("频道 119 的 CMD2045 被次元回廊接走（返回 %v），应放行给 dispatchLegion", got)
	}

	// ② 次元回廊频道（84 = Hall of Dimensions）⇒ 应当接管（这里只要求"不是放行"，
	//    具体帧内容由 dimension_cloister_*_test.go 负责）。
	cloister := &gameConnection{
		bootstrapped: true,
		worldState:   &worldSession{channelType: 84},
	}
	if got := cloister.dispatchEvildom(frame); got == dispatchNext {
		t.Fatal("频道 84 的 CMD2045 被放行了：次元回廊自己的进图确认帧没人接管")
	}
}
