package main

import (
	"bufio"       // 提供缓冲I/O功能
	"fmt"         // 格式化输入输出
	"math/rand"   // 随机数生成
	"os"          // 操作系统功能
	"strings"     // 字符串处理
	"time"        // 时间处理
)

// 游戏常量定义
const (
	MAX_PROPERTIES = 100 // 最大属性数量
	MAX_PLAYERS    = 5   // 最大玩家数量
	START_MONEY    = 1500 // 初始资金
	BOARD_SIZE     = 100 // 游戏板大小
)

// AI难度级别常量
const (
	AI_NOVICE     = "novice"      // 新手AI
	AI_INTERMEDIATE = "intermediate" // 中级AI
	AI_ADVANCED   = "advanced"    // 高级AI
	AI_EXPERT     = "expert"      // 专家AI
)

// 属性结构体
type Property struct {
	Name   string // 属性名称
	Price  int    // 购买价格
	Rent   int    // 租金
	Owner  int    // 所有者ID (-1表示无主)
	Color  string // 颜色组
	Group  int    // 颜色组ID
}

// 玩家结构体
type Player struct {
	Name        string // 玩家名称
	Position    int    // 当前位置
	Money       int    // 资金
	Bankrupt    bool   // 是否破产
	Properties  []int  // 拥有的属性ID列表
	IsAI        bool   // 是否为AI玩家
	AIDifficulty string // AI难度级别
}

// 全局变量
var properties [MAX_PROPERTIES]Property // 所有属性
var players [MAX_PLAYERS]Player           // 所有玩家
var numPlayers int                       // 实际玩家数量
var currentPlayer int                    // 当前玩家索引

// 属性组映射
var propertyGroups = map[string]int{
	"brown":      0, // 棕色组
	"light blue": 1, // 浅蓝组
	"pink":       2, // 粉色组
	"orange":     3, // 橙色组
	"red":        4, // 红色组
	"yellow":     5, // 黄色组
	"green":      6, // 绿色组
	"blue":       7, // 蓝色组
	"station":    8, // 车站组
	"utility":    9, // 公用事业组
}

// 初始化游戏属性
func initializeProperties() {
	// 基础属性模板
	baseProperties := []struct {
		name  string
		price int
		rent  int
		color string
		group int
	}{
		{"Start", 0, 0, "special", -1},              // 起点
		{"Old Kent Road", 60, 4, "brown", 0},        // 棕色组属性
		{"Community Chest", 0, 0, "special", -1},     // 公益金
		{"Whitechapel Road", 60, 4, "brown", 0},     // 棕色组属性
		{"Income Tax", 0, 200, "special", -1},       // 所得税
		{"Kings Cross Station", 200, 25, "station", 8}, // 车站
		{"The Angel Islington", 100, 6, "light blue", 1}, // 浅蓝组属性
		{"Chance", 0, 0, "special", -1},              // 机会卡
		{"Euston Road", 100, 6, "light blue", 1},     // 浅蓝组属性
		{"Pentonville Road", 120, 8, "light blue", 1}, // 浅蓝组属性
		{"Jail", 0, 0, "special", -1},               // 监狱
		{"Pall Mall", 140, 10, "pink", 2},           // 粉色组属性
		{"Electric Company", 150, 0, "utility", 9},  // 公用事业
		{"Whitehall", 140, 10, "pink", 2},            // 粉色组属性
		{"Northumberland Avenue", 160, 12, "pink", 2}, // 粉色组属性
		{"Marylebone Station", 200, 25, "station", 8}, // 车站
		{"Bow Street", 180, 14, "orange", 3},         // 橙色组属性
		{"Community Chest", 0, 0, "special", -1},     // 公益金
		{"Marlborough Street", 180, 14, "orange", 3}, // 橙色组属性
		{"Vine Street", 200, 16, "orange", 3},        // 橙色组属性
		{"Free Parking", 0, 0, "special", -1},        // 免费停车
		{"Strand", 220, 18, "red", 4},               // 红色组属性
		{"Chance", 0, 0, "special", -1},             // 机会卡
		{"Fleet Street", 220, 18, "red", 4},          // 红色组属性
	}

	// 扩展属性
	extendedProperties := []struct {
		name  string
		price int
		rent  int
		color string
		group int
	}{
		{"Trafalgar Square", 240, 20, "yellow", 5},     // 黄色组属性
		{"Leicester Square", 240, 20, "yellow", 5},     // 黄色组属性
		{"Coventry Street", 260, 22, "yellow", 5},       // 黄色组属性
		{"Water Works", 150, 0, "utility", 9},          // 公用事业
		{"Piccadilly", 260, 22, "green", 6},             // 绿色组属性
		{"Regent Street", 280, 24, "green", 6},         // 绿色组属性
		{"Oxford Street", 300, 26, "green", 6},          // 绿色组属性
		{"Bond Street", 300, 26, "green", 6},            // 绿色组属性
		{"Liverpool St. Station", 200, 25, "station", 8}, // 车站
		{"Park Lane", 350, 35, "blue", 7},              // 蓝色组属性
		{"Mayfair", 400, 50, "blue", 7},                // 蓝色组属性
		{"Chance", 0, 0, "special", -1},                // 机会卡
		{"Community Chest", 0, 0, "special", -1},       // 公益金
		{"Luxury Tax", 0, 100, "special", -1},          // 豪华税
		{"Go To Jail", 0, 0, "special", -1},            // 入狱
	}

	// 填充属性数组
	for i := 0; i < BOARD_SIZE; i++ {
		if i < len(baseProperties) {
			// 使用基础属性填充前部分
			properties[i] = Property{
				Name:  baseProperties[i].name,
				Price: baseProperties[i].price,
				Rent:  baseProperties[i].rent,
				Owner: -1,
				Color: baseProperties[i].color,
				Group: baseProperties[i].group,
			}
		} else {
			// 循环使用扩展属性填充剩余部分
			propIndex := (i - len(baseProperties)) % len(extendedProperties)
			properties[i] = Property{
				Name:  fmt.Sprintf("%s %d", extendedProperties[propIndex].name, i),
				Price: extendedProperties[propIndex].price,
				Rent:  extendedProperties[propIndex].rent,
				Owner: -1,
				Color: extendedProperties[propIndex].color,
				Group: extendedProperties[propIndex].group,
			}
		}
	}
}

// 掷骰子函数
func rollDie() int {
	return rand.Intn(6) + 1 // 返回1-6的随机数
}

// 显示游戏板
func displayBoard() {
	fmt.Println("\n===== MILLIONAIRE TYCOON =====")
	// 每行显示5个格子
	for i := 0; i < BOARD_SIZE; i += 5 {
		for j := 0; j < 5 && i+j < BOARD_SIZE; j++ {
			idx := i + j
			prop := properties[idx]
			// 显示格子编号和名称
			fmt.Printf("%3d. %-25s", idx, prop.Name)
			
			// 显示价格或所有者信息
			if prop.Owner == -1 && prop.Price > 0 {
				fmt.Printf(" [Price: $%d]", prop.Price)
			} else if prop.Owner >= 0 {
				fmt.Printf(" [Owner: %s]", players[prop.Owner].Name)
			}
			
			// 显示当前位置的玩家
			for p := 0; p < numPlayers; p++ {
				if players[p].Position == idx && !players[p].Bankrupt {
					fmt.Printf(" <%s>", players[p].Name)
				}
			}
			fmt.Println()
		}
		fmt.Println()
	}
	fmt.Println("==============================")
}

// AI购买决策函数
func aiBuyDecision(playerID, propertyID int) bool {
	player := players[playerID]
	prop := properties[propertyID]
	
	// 根据AI难度级别采用不同策略
	switch player.AIDifficulty {
	case AI_NOVICE:
		// 新手AI: 50%概率购买任何房产
		return rand.Intn(2) == 0
		
	case AI_INTERMEDIATE:
		// 中级AI: 基于租金/价格比率决策
		rentRatio := float64(prop.Rent) / float64(prop.Price)
		cashReserve := player.Money - prop.Price
		
		// 保留至少$200现金
		if cashReserve < 200 {
			return false
		}
		
		// 租金/价格比率 > 0.15 则购买
		return rentRatio > 0.15
		
	case AI_ADVANCED:
		// 高级AI: 策略性购买
		// 1. 优先购买车站和公用事业
		if prop.Group == 8 || prop.Group == 9 {
			return true
		}
		
		// 2. 检查是否能完成颜色组
		groupProperties := getPropertiesInGroup(prop.Group)
		ownedInGroup := countOwnedInGroup(playerID, prop.Group)
		
		// 如果拥有该组中一半以上的房产，则购买以完成垄断
		if ownedInGroup >= len(groupProperties)/2 {
			return true
		}
		
		// 3. 靠近起点的房产价值更高
		positionValue := 1.0 - float64(prop.Group)/10.0
		rentRatio := float64(prop.Rent) / float64(prop.Price)
		return (rentRatio + positionValue*0.2) > 0.18
		
	case AI_EXPERT:
		// 专家AI: 高级策略
		// 1. 总是购买车站和公用事业
		if prop.Group == 8 || prop.Group == 9 {
			return true
		}
		
		// 2. 检查对手是否接近完成该颜色组
		groupProperties := getPropertiesInGroup(prop.Group)
		for _, p := range players {
			if p.IsAI || p.Bankrupt || p.Name == player.Name {
				continue
			}
			
			if countOwnedInGroup(findPlayerIndex(p.Name), prop.Group) >= len(groupProperties)-1 {
				// 阻止对手完成垄断
				return true
			}
		}
		
		// 3. 评估房产的长期价值
		groupValue := float64(countOwnedInGroup(playerID, prop.Group)+1) / float64(len(groupProperties))
		rentRatio := float64(prop.Rent) / float64(prop.Price)
		positionValue := 1.0 - float64(prop.Group)/10.0
		
		// 综合评分
		score := rentRatio*0.5 + groupValue*0.3 + positionValue*0.2
		return score > 0.25 && player.Money-prop.Price > 500
	}
	
	return false
}

// 获取同组的所有房产
func getPropertiesInGroup(group int) []int {
	var result []int
	for i, prop := range properties {
		if prop.Group == group {
			result = append(result, i)
		}
	}
	return result
}

// 计算玩家在某个组中拥有的房产数量
func countOwnedInGroup(playerID, group int) int {
	count := 0
	for _, propID := range players[playerID].Properties {
		if properties[propID].Group == group {
			count++
		}
	}
	return count
}

// 处理房产逻辑
func handleProperty(playerID, propertyID int) {
	player := &players[playerID]
	prop := &properties[propertyID]
	
	fmt.Printf("\n%s landed on %s\n", player.Name, prop.Name)
	
	// 处理无主房产
	if prop.Owner == -1 && prop.Price > 0 {
		// 玩家有足够资金购买
		if player.Money >= prop.Price {
			if player.IsAI {
				// AI决策
				if aiBuyDecision(playerID, propertyID) {
					player.Money -= prop.Price
					prop.Owner = playerID
					player.Properties = append(player.Properties, propertyID)
					fmt.Printf("%s bought %s!\n", player.Name, prop.Name)
				} else {
					fmt.Printf("%s decided not to buy %s\n", player.Name, prop.Name)
				}
			} else {
				// 人类玩家购买决策
				fmt.Printf("Buy %s for $%d? (y/n): ", prop.Name, prop.Price)
				reader := bufio.NewReader(os.Stdin)
				choice, _ := reader.ReadString('\n')
				choice = strings.TrimSpace(choice)
				
				if strings.ToLower(choice) == "y" {
					player.Money -= prop.Price
					prop.Owner = playerID
					player.Properties = append(player.Properties, propertyID)
					fmt.Printf("%s bought %s!\n", player.Name, prop.Name)
				}
			}
		} else {
			fmt.Printf("Not enough money to buy %s!\n", prop.Name)
		}
	} else if prop.Owner != playerID && prop.Owner != -1 {
		// 向所有者支付租金
		owner := &players[prop.Owner]
		rent := prop.Rent
		
		// 特殊租金规则
		if prop.Color == "station" {
			// 计算同一玩家拥有的车站数量
			stationCount := 0
			for _, propID := range owner.Properties {
				if properties[propID].Color == "station" {
					stationCount++
				}
			}
			rent = 25 * stationCount
		} else if prop.Color == "utility" {
			// 根据骰子点数计算公用事业租金
			roll := rollDie()
			rent = roll * 10
			fmt.Printf("Utility rent based on dice roll (%d): $%d\n", roll, rent)
		}
		
		fmt.Printf("%s pays $%d rent to %s\n", player.Name, rent, owner.Name)
		player.Money -= rent
		owner.Money += rent
		
		// 检查玩家是否破产
		if player.Money < 0 {
			fmt.Printf("%s is BANKRUPT!\n", player.Name)
			player.Bankrupt = true
			// 破产玩家的房产变为无主
			for _, propID := range player.Properties {
				properties[propID].Owner = -1
			}
			player.Properties = nil
		}
	}
}

// 处理特殊格子
func handleSpecialSpace(playerID, position int) {
	player := &players[playerID]
	
	switch position {
	case 0: // 起点
		player.Money += 200
		fmt.Printf("%s passed Start! Collect $200\n", player.Name)
	case 4: // 所得税
		player.Money -= 200
		fmt.Printf("%s paid Income Tax of $200\n", player.Name)
	case 10: // 监狱
		fmt.Printf("%s is just visiting Jail\n", player.Name)
	case 20: // 免费停车
		fmt.Printf("%s is resting at Free Parking\n", player.Name)
	case 15: // 豪华税
		player.Money -= 100
		fmt.Printf("%s paid Luxury Tax of $100\n", player.Name)
	case 30: // 入狱
		player.Position = 10
		fmt.Printf("%s was sent to Jail!\n", player.Name)
	default: // 机会/公益金
		if position == 2 || position == 7 || position == 17 || position == 22 || 
		   position == 32 || position == 37 || position == 47 || position == 52 || 
		   position == 62 || position == 67 || position == 77 || position == 82 || 
		   position == 92 || position == 97 {
			drawCard(playerID)
		}
	}
}

// 抽卡
func drawCard(playerID int) {
	player := &players[playerID]
	cards := []string{
		"Advance to Go. Collect $200", // 前进到起点
		"Bank error in your favor. Collect $100", // 银行错误
		"Doctor's fees. Pay $50", // 医疗费
		"From sale of stock you get $50", // 股票收益
		"Get Out of Jail Free", // 免狱卡
		"Go to Jail", // 入狱
		"Holiday fund matures. Receive $100", // 假期基金
		"Income tax refund. Collect $20", // 退税
		"It is your birthday. Collect $10 from each player", // 生日收礼
		"Life insurance matures. Collect $100", // 保险到期
		"Pay hospital fees of $100", // 医院费用
		"Pay school fees of $50", // 学费
		"Receive $25 consultancy fee", // 咨询费
		"You have won second prize in a beauty contest. Collect $10", // 选美比赛
		"You inherit $100", // 继承遗产
	}
	
	// 随机抽取一张卡
	card := cards[rand.Intn(len(cards))]
	fmt.Printf("Card drawn: %s\n", card)
	
	// 处理卡片效果
	switch {
	case strings.Contains(card, "Collect $200"):
		player.Money += 200
	case strings.Contains(card, "Collect $100"):
		player.Money += 100
	case strings.Contains(card, "Pay $50"):
		player.Money -= 50
	case strings.Contains(card, "Collect $20"):
		player.Money += 20
	case strings.Contains(card, "Collect $10 from each player"):
		// 从每个玩家收取10美元
		for i := 0; i < numPlayers; i++ {
			if i != playerID && !players[i].Bankrupt {
				players[i].Money -= 10
				player.Money += 10
			}
		}
	case strings.Contains(card, "Pay $100"):
		player.Money -= 100
	case strings.Contains(card, "Go to Jail"):
		player.Position = 10
		fmt.Printf("%s was sent to Jail!\n", player.Name)
	}
}

// 玩家回合
func playerTurn(playerID int) {
	player := &players[playerID]
	
	// 跳过破产玩家
	if player.Bankrupt {
		return
	}
	
	fmt.Printf("\n--- %s's turn ---\n", player.Name)
	fmt.Printf("Money: $%d\n", player.Money)
	
	if !player.IsAI {
		// 人类玩家等待输入
		fmt.Print("Press Enter to roll the dice...")
		bufio.NewReader(os.Stdin).ReadString('\n')
	} else {
		// AI玩家自动掷骰子
		fmt.Printf("%s is thinking...\n", player.Name)
		time.Sleep(1 * time.Second)
	}
	
	// 掷骰子
	roll := rollDie()
	fmt.Printf("%s rolled a %d\n", player.Name, roll)
	
	// 移动玩家位置
	player.Position = (player.Position + roll) % BOARD_SIZE
	
	// 检查是否经过起点
	if player.Position < roll {
		player.Money += 200
		fmt.Printf("%s passed Start! Collect $200\n", player.Name)
	}
	
	// 处理当前位置
	if properties[player.Position].Price > 0 {
		handleProperty(playerID, player.Position)
	} else {
		handleSpecialSpace(playerID, player.Position)
	}
}

// 检查游戏是否结束
func checkGameOver() bool {
	activePlayers := 0
	for i := 0; i < numPlayers; i++ {
		if !players[i].Bankrupt {
			activePlayers++
		}
	}
	// 只剩一个玩家时游戏结束
	return activePlayers <= 1
}

// 宣布获胜者
func declareWinner() {
	for i := 0; i < numPlayers; i++ {
		if !players[i].Bankrupt {
			fmt.Println("\n================================")
			fmt.Printf("  %s WINS THE MILLIONAIRE TYCOON GAME!\n", players[i].Name)
			fmt.Printf("  Final wealth: $%d\n", players[i].Money)
			fmt.Printf("  Properties owned: %d\n", len(players[i].Properties))
			fmt.Println("================================")
			return
		}
	}
}

// 查找玩家索引
func findPlayerIndex(name string) int {
	for i, player := range players {
		if player.Name == name {
			return i
		}
	}
	return -1
}

// 选择AI难度
func selectAIDifficulty() string {
	difficulties := []string{AI_NOVICE, AI_INTERMEDIATE, AI_ADVANCED, AI_EXPERT}
	fmt.Println("\nSelect AI difficulty:")
	for i, diff := range difficulties {
		fmt.Printf("%d. %s\n", i+1, diff)
	}
	
	var choice int
	fmt.Print("Enter choice (1-4): ")
	_, err := fmt.Scan(&choice)
	if err != nil || choice < 1 || choice > 4 {
		return AI_INTERMEDIATE
	}
	return difficulties[choice-1]
}

// 主函数
func main() {
	rand.Seed(time.Now().UnixNano()) // 初始化随机数种子
	
	fmt.Println("=== MILLIONAIRE TYCOON GAME ===")
	fmt.Print("Enter number of players (2-5): ")
	fmt.Scan(&numPlayers) // 获取玩家数量
	
	// 验证玩家数量
	if numPlayers < 2 || numPlayers > MAX_PLAYERS {
		fmt.Printf("Invalid number of players. Must be between 2 and %d. Exiting.\n", MAX_PLAYERS)
		return
	}
	
	reader := bufio.NewReader(os.Stdin)
	// 初始化玩家
	for i := 0; i < numPlayers; i++ {
		fmt.Printf("Enter name for Player %d: ", i+1)
		name, _ := reader.ReadString('\n')
		name = strings.TrimSpace(name)
		
		var isAI bool
		fmt.Printf("Is %s an AI player? (y/n): ", name)
		aiChoice, _ := reader.ReadString('\n')
		aiChoice = strings.TrimSpace(aiChoice)
		isAI = strings.ToLower(aiChoice) == "y"
		
		var aiDifficulty string
		if isAI {
			aiDifficulty = selectAIDifficulty()
		}
		
		// 创建玩家
		players[i] = Player{
			Name:        name,
			Position:    0,
			Money:       START_MONEY,
			Bankrupt:    false,
			Properties:  []int{},
			IsAI:        isAI,
			AIDifficulty: aiDifficulty,
		}
	}
	
	initializeProperties() // 初始化
	// 主循环
	for {
		displayBoard() // 显示游戏板
		playerTurn(currentPlayer) // 当前玩家
		
		// 检查游戏是否结束
		if checkGameOver() {
			declareWinner() // 宣布获胜者
			break
		}
		
		// 切换到下一个玩家
		currentPlayer = (currentPlayer + 1) % numPlayers
	}
}

