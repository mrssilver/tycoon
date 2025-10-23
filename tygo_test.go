
package main

import (
	"os"
	"runtime"
	"runtime/pprof"
	"testing"
	"time"
)

// ⏱️ 基准测试：游戏初始化
func BenchmarkGameInitialization(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		initializeProperties()
	}
}

// ⏱️ 基准测试：AI决策
func BenchmarkAIBuyDecision(b *testing.B) {
	initializeProperties()
	player := Player{
		Name:        "AI Player",
		Money:       5000,
		IsAI:        true,
		AIDifficulty: AI_EXPERT,
	}
	players[0] = player
	propertyID := 5 // Kings Cross Station
	
	b.ResetTimer()
	b.ReportAllocs()
	
	for i := 0; i < b.N; i++ {
		aiBuyDecision(0, propertyID)
	}
}

// ⏱️ 基准测试：处理房产
func BenchmarkHandleProperty(b *testing.B) {
	initializeProperties()
	player := Player{
		Name:        "Test Player",
		Money:       2000,
		Properties:  []int{},
	}
	players[0] = player
	propertyID := 5 // Kings Cross Station
	
	b.ResetTimer()
	b.ReportAllocs()
	
	for i := 0; i < b.N; i++ {
		// 重置状态
		properties[propertyID].Owner = -1
		players[0].Money = 2000
		players[0].Properties = []int{}
		
		handleProperty(0, propertyID)
	}
}

// ⏱️ 基准测试：玩家回合
func BenchmarkPlayerTurn(b *testing.B) {
	initializeProperties()
	player := Player{
		Name: "Test Player",
		Position: 0,
		Money: 1500,
	}
	players[0] = player
	
	b.ResetTimer()
	b.ReportAllocs()
	
	for i := 0; i < b.N; i++ {
		// 重置位置
		players[0].Position = 0
		playerTurn(0)
	}
}

// 🔥 CPU剖析测试
func TestCPUProfile(t *testing.T) {
	f, err := os.Create("cpuprofile.out")
	if err != nil {
		t.Fatal("🔥 无法创建CPU剖析文件: ", err)
	}
	defer f.Close()
	
	if err := pprof.StartCPUProfile(f); err != nil {
		t.Fatal("🔥 无法启动CPU剖析: ", err)
	}
	defer pprof.StopCPUProfile()
	
	// 🎮 运行游戏模拟
	runGameSimulation(1000)
}

// 💾 内存剖析测试
func TestMemoryProfile(t *testing.T) {
	f, err := os.Create("memprofile.out")
	if err != nil {
		t.Fatal("💾 无法创建内存剖析文件: ", err)
	}
	defer f.Close()
	
	// 🎮 运行游戏模拟
	runGameSimulation(1000)
	
	// 🧹 收集内存剖析数据
	runtime.GC() // 确保收集最新内存数据
	if err := pprof.WriteHeapProfile(f); err != nil {
		t.Fatal("💾 无法写入内存剖析: ", err)
	}
}

// 🎮 运行游戏模拟
func runGameSimulation(turns int) {
	// 🏁 初始化游戏
	initializeProperties()
	numPlayers = 4
	for i := 0; i < numPlayers; i++ {
		players[i] = Player{
			Name:        fmt.Sprintf("Player %d", i+1),
			Position:    0,
			Money:       START_MONEY,
			Bankrupt:    false,
			Properties:  make([]int, 0, 20),
			IsAI:        true,
			AIDifficulty: AI_ADVANCED,
		}
	}
	currentPlayer = 0
	
	// 🔁 模拟指定回合数
	for turnCount := 0; turnCount < turns; turnCount++ {
		playerTurn(currentPlayer)
		
		if checkGameOver() {
			// 🔄 重置游戏继续测试
			for i := 0; i < numPlayers; i++ {
				players[i].Position = 0
				players[i].Money = START_MONEY
				players[i].Bankrupt = false
				players[i].Properties = make([]int, 0, 20)
			}
			initializeProperties()
			currentPlayer = 0
		} else {
			currentPlayer = (currentPlayer + 1) % numPlayers
		}
	}
}

// 🧪 单元测试：游戏初始化
func TestGameInitialization(t *testing.T) {
	initializeProperties()
	
	if len(properties) != BOARD_SIZE {
		t.Errorf("📏 属性数量错误，预期 %d，实际 %d", BOARD_SIZE, len(properties))
	}
	
	if properties[0].Name != "Start" {
		t.Errorf("📍 第一个属性名称错误，预期 'Start'，实际 '%s'", properties[0].Name)
	}
}

// 🧪 单元测试：AI购买决策
func TestAIBuyDecision(t *testing.T) {
	initializeProperties()
	player := Player{
		Name:        "AI Player",
		Money:       5000,
		IsAI:        true,
		AIDifficulty: AI_EXPERT,
	}
	players[0] = player
	propertyID := 5 // Kings Cross Station
	
	// 🧠 专家AI应该购买车站
	if !aiBuyDecision(0, propertyID) {
		t.Error("🧠 专家AI应该购买车站")
	}
	
	// 🎲 新手AI随机决策，但至少运行一次
	players[0].AIDifficulty = AI_NOVICE
	aiBuyDecision(0, propertyID)
}

// 🧪 单元测试：房产处理
func TestHandleProperty(t *testing.T) {
	initializeProperties()
	player := Player{
		Name:        "Test Player",
		Money:       2000,
		Properties:  []int{},
	}
	players[0] = player
	propertyID := 5 // Kings Cross Station
	
	// 🏠 测试购买房产
	handleProperty(0, propertyID)
	if properties[propertyID].Owner != 0 {
		t.Error("🏠 玩家应该拥有该房产")
	}
	
	// 💰 测试支付租金
	players[1] = Player{Name: "Owner", Money: 1000}
	properties[propertyID].Owner = 1
	players[0].Money = 2000
	handleProperty(0, propertyID)
	if players[0].Money != 2000 - properties[propertyID].Rent {
		t.Errorf("💰 租金支付错误，预期 %d，实际 %d", 2000 - properties[propertyID].Rent, players[0].Money)
	}
}

// 🧪 单元测试：玩家回合
func TestPlayerTurn(t *testing.T) {
	initializeProperties()
	player := Player{
		Name:     "Test Player",
		Position: 0,
		Money:    START_MONEY,
	}
	players[0] = player
	
	// 🎲 模拟掷骰子移动
	playerTurn(0)
	if players[0].Position <= 0 || players[0].Position > 6 {
		t.Errorf("📍 玩家位置错误，预期 1-6，实际 %d", players[0].Position)
	}
}

// 🧪 单元测试：游戏结束条件
func TestGameOverCondition(t *testing.T) {
	initializeProperties()
	
	// 💸 设置所有玩家破产
	for i := range players {
		players[i].Bankrupt = true
	}
	players[0].Bankrupt = false
	
	if !checkGameOver() {
		t.Error("🏁 游戏应该结束")
	}
}

// 🧪 单元测试：属性分组
func TestPropertyGroups(t *testing.T) {
	initializeProperties()
	
	// 🟤 测试棕色组
	brownGroup := getPropertiesInGroup(0)
	if len(brownGroup) != 2 {
		t.Errorf("🟤 棕色组应该包含2个属性，实际 %d", len(brownGroup))
	}
	
	// 🚉 测试车站组
	stationGroup := getPropertiesInGroup(8)
	if len(stationGroup) != 4 {
		t.Errorf("🚉 车站组应该包含4个属性，实际 %d", len(stationGroup))
	}
}
