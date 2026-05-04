# 输血科血液缓冲库存排队论计算器

用 M/M/c 排队论模拟输血申请到达与血液发放服务，输入历史输血数据，输出排队队长分布、手术延误概率和最优缓冲库存建议，附带血液有效期预警和库存浪费率分析。

## 功能特性

- **M/M/c 排队论引擎**：计算稳态概率分布、期望队长、期望等待时间、延误概率
- **血液有效期管理**：FIFO 出库、过期标记、浪费率分析、最优补货策略
- **血型系统**：ABO/Rh 兼容性判断
- **缓冲库存计算**：整合排队论和库存管理，计算最优缓冲库存
- **CLI 工具**：simulate、inventory、buffer、report、sensitivity、data 等子命令
- **ASCII 可视化**：队长分布直方图、库存状态条形图

## 技术栈

- Golang
- spf13/cobra (CLI)
- spf13/viper (配置管理)

## 安装

```bash
go install
```

## Shell 补全

### Bash 补全

```bash
# 临时启用（当前会话）
source <(blood-bank-queue completion bash)

# 永久启用
sudo cp scripts/shell_complete.sh /etc/bash_completion.d/
source /etc/bash_completion.d/shell_complete.sh
```

### Zsh 补全

```bash
# 临时启用
autoload -Uz compinit && compinit
blood-bank-queue completion zsh > ~/.zfunc/_blood-bank-queue
echo 'fpath=(~/.zfunc $fpath)' >> ~/.zshrc
autoload -U blood-bank-queue && compdef _blood-bank-queue blood-bank-queue
```

## 使用方法

### 模拟输血排队系统

```bash
blood-bank-queue simulate --arrival-rate 4 --service-rate 1 --servers 3 --hours 8
```

### 计算缓冲库存

```bash
blood-bank-queue buffer --lambda 4 --mu 1 --servers 3 --inventory-file data/sample_inventory.json
```

### 查看帮助

```bash
blood-bank-queue --help
blood-bank-queue simulate --help
```

### 子命令详解

#### simulate - 排队论仿真

```bash
# 基础用法
blood-bank-queue simulate --arrival-rate 4 --service-rate 1 --servers 3

# 指定模拟时长
blood-bank-queue simulate -a 4 -s 1 -c 3 --hours 12

# JSON 输出
blood-bank-queue simulate -a 4 -s 1 -c 3 --output json
```

#### buffer - 缓冲库存计算

```bash
# 指定排队论参数和库存文件
blood-bank-queue buffer --lambda 4 --mu 1 --servers 3 --inventory-file data/sample_inventory.json

# 显示进度
blood-bank-queue buffer -a 4 -s 1 -c 3 --inventory-file data/sample_inventory.json --progress

# JSON 输出
blood-bank-queue buffer -a 4 -s 1 -c 3 --output json
```

#### inventory - 血液库存管理

```bash
# 查看当前库存
blood-bank-queue inventory list

# 添加血液单位
blood-bank-queue inventory add --blood-type A+ --units 10

# 消耗血液（FIFO）
blood-bank-queue inventory consume --blood-type A+ --units 2

# 检查过期血液
blood-bank-queue inventory expire
```

#### report - 生成分析报告

```bash
# 生成 JSON 格式报告
blood-bank-queue report --input-dir data/ --output-file report.json --format json

# 生成 CSV 格式报告
blood-bank-queue report --input-dir data/ --output-file report.csv --format csv
```

#### sensitivity - 参数敏感性分析

```bash
# 到达率范围分析
blood-bank-queue sensitivity --lambda-min 2 --lambda-max 6 --servers 3

# 多窗口数对比
blood-bank-queue sensitivity --lambda-min 2 --lambda-max 6 --servers 2 --servers-max 5

# 显示进度
blood-bank-queue sensitivity --lambda-min 2 --lambda-max 6 --servers 2 --progress
```

#### data - 数据管理

```bash
# 生成模拟数据
blood-bank-queue data generate --output-dir data/

# 验证数据文件
blood-bank-queue data validate --input-dir data/

# 查看数据统计
blood-bank-queue data stats --input-dir data/
```

## 输出字段说明

| 字段 | 说明 |
|------|------|
| λ (lambda) | 到达率，单位：申请/小时 |
| μ (mu) | 服务率，单位：服务/小时/窗口 |
| c | 窗口数量 |
| ρ (rho) | 系统利用率，rho = λ/(c*μ) |
| Lq | 期望等待队长（排队中的人数） |
| L | 期望系统长度（排队+服务中的人数） |
| Wq | 期望等待时间（小时） |
| W | 期望系统时间（小时） |
| P0 | 立即服务概率（无需等待） |
| P(delay) | 延误概率（需要等待） |

## 注意事项

- **血液有效期**：血液制品有严格的有效期（通常35-42天），系统会自动追踪先入先出原则
- **数据格式**：JSON 数据文件须符合指定格式，日期使用 ISO 8601 格式
- **系统稳定性**：当 ρ >= 1 时，系统不稳定，需要调整参数或增加窗口数
- **蒙特卡洛模拟**：缓冲库存计算使用蒙特卡洛模拟（默认1000次），可通过 --monte-carlo-runs 调整

## 项目结构

```
blood-bank-queue/
├── cmd/           # CLI 命令
├── pkg/           # 核心库
│   ├── queue/     # 排队论引擎
│   ├── inventory/ # 库存管理
│   ├── data/      # 数据加载
│   ├── calculator/# 缓冲计算
│   └── visual/   # 可视化
├── data/          # 示例数据
└── templates/     # 模板
```

## 数据格式

### 输血申请到达记录 (sample_arrivals.json)

```json
{
  "arrivals": [
    {"timestamp": "2024-01-01T08:00:00Z", "blood_type": "A+", "urgency": "normal"},
    {"timestamp": "2024-01-01T08:15:00Z", "blood_type": "O-", "urgency": "urgent"}
  ]
}
```

### 血液库存 (sample_inventory.json)

```json
{
  "inventory": {
    "A+": 10,
    "A-": 5,
    "B+": 8,
    "B-": 3,
    "AB+": 4,
    "AB-": 2,
    "O+": 12,
    "O-": 6
  }
}
```

## 输出示例

```
=== 输血科排队论模拟结果 ===
到达率 λ: 4.00 人/小时
服务率 μ: 1.00 人/小时/窗口
窗口数 c: 3
系统利用率 ρ: 1.33

期望队长 Lq: N/A (系统不稳定)
期望等待时间 Wq: N/A (系统不稳定)
延误概率: 100.00%

⚠️ 系统过载！建议增加窗口数或降低到达率
```

---

## 支持作者

如果您觉得这个项目对您有帮助，欢迎打赏支持！
Wechat:gdgdmp
![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| 币种 | 地址 |
|------|------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |
