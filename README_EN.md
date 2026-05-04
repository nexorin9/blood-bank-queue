# Blood Bank Queue Calculator for Transfusion Department

Simulates blood transfusion request arrivals and blood dispensing services using M/M/c queuing theory. Input historical transfusion data to output queue length distribution, surgery delay probability, and optimal buffer stock recommendations, with blood expiration warnings and inventory waste rate analysis.

## Features

- **M/M/c Queuing Theory Engine**: Calculates steady-state probability distribution, expected queue length, expected waiting time, and delay probability
- **Blood Expiration Management**: FIFO dispatch, expiration marking, waste rate analysis, optimal replenishment strategy
- **Blood Type System**: ABO/Rh compatibility checking
- **Buffer Stock Calculation**: Integrates queuing theory and inventory management to calculate optimal buffer stock
- **CLI Tool**: Subcommands for simulate, inventory, buffer, report, sensitivity, data, and more
- **ASCII Visualization**: Queue length distribution histograms, inventory status bar charts

## Tech Stack

- Golang
- spf13/cobra (CLI)
- spf13/viper (Configuration Management)

## Installation

```bash
go install
```

## Shell Completion

### Bash Completion

```bash
# Enable temporarily (current session)
source <(blood-bank-queue completion bash)

# Enable permanently
sudo cp scripts/shell_complete.sh /etc/bash_completion.d/
source /etc/bash_completion.d/shell_complete.sh
```

### Zsh Completion

```bash
# Enable temporarily
autoload -Uz compinit && compinit
blood-bank-queue completion zsh > ~/.zfunc/_blood-bank-queue
echo 'fpath=(~/.zfunc $fpath)' >> ~/.zshrc
autoload -U blood-bank-queue && compdef _blood-bank-queue blood-bank-queue
```

## Usage

### Simulate Transfusion Queuing System

```bash
blood-bank-queue simulate --arrival-rate 4 --service-rate 1 --servers 3 --hours 8
```

### Calculate Buffer Stock

```bash
blood-bank-queue buffer --lambda 4 --mu 1 --servers 3 --inventory-file data/sample_inventory.json
```

### View Help

```bash
blood-bank-queue --help
blood-bank-queue simulate --help
```

### Subcommand Details

#### simulate - Queuing Theory Simulation

```bash
# Basic usage
blood-bank-queue simulate --arrival-rate 4 --service-rate 1 --servers 3

# Specify simulation duration
blood-bank-queue simulate -a 4 -s 1 -c 3 --hours 12

# JSON output
blood-bank-queue simulate -a 4 -s 1 -c 3 --output json
```

#### buffer - Buffer Stock Calculation

```bash
# Specify queuing theory parameters and inventory file
blood-bank-queue buffer --lambda 4 --mu 1 --servers 3 --inventory-file data/sample_inventory.json

# Show progress
blood-bank-queue buffer -a 4 -s 1 -c 3 --inventory-file data/sample_inventory.json --progress

# JSON output
blood-bank-queue buffer -a 4 -s 1 -c 3 --output json
```

#### inventory - Blood Inventory Management

```bash
# View current inventory
blood-bank-queue inventory list

# Add blood units
blood-bank-queue inventory add --blood-type A+ --units 10

# Consume blood (FIFO)
blood-bank-queue inventory consume --blood-type A+ --units 2

# Check expired blood
blood-bank-queue inventory expire
```

#### report - Generate Analysis Report

```bash
# Generate JSON format report
blood-bank-queue report --input-dir data/ --output-file report.json --format json

# Generate CSV format report
blood-bank-queue report --input-dir data/ --output-file report.csv --format csv
```

#### sensitivity - Parameter Sensitivity Analysis

```bash
# Arrival rate range analysis
blood-bank-queue sensitivity --lambda-min 2 --lambda-max 6 --servers 3

# Multiple server counts comparison
blood-bank-queue sensitivity --lambda-min 2 --lambda-max 6 --servers 2 --servers-max 5

# Show progress
blood-bank-queue sensitivity --lambda-min 2 --lambda-max 6 --servers 2 --progress
```

#### data - Data Management

```bash
# Generate simulated data
blood-bank-queue data generate --output-dir data/

# Validate data files
blood-bank-queue data validate --input-dir data/

# View data statistics
blood-bank-queue data stats --input-dir data/
```

## Output Field Descriptions

| Field | Description |
|-------|-------------|
| λ (lambda) | Arrival rate, unit: requests/hour |
| μ (mu) | Service rate, unit: services/hour/window |
| c | Number of service windows |
| ρ (rho) | System utilization, rho = λ/(c*μ) |
| Lq | Expected queue length (number of people waiting) |
| L | Expected system length (queue + in-service) |
| Wq | Expected waiting time (hours) |
| W | Expected system time (hours) |
| P0 | Probability of immediate service (no wait) |
| P(delay) | Delay probability (needs to wait) |

## Notes

- **Blood Expiration**: Blood products have strict expiration periods (typically 35-42 days). The system automatically tracks FIFO principles
- **Data Format**: JSON data files must conform to the specified format, with dates in ISO 8601 format
- **System Stability**: When ρ >= 1, the system is unstable; parameters need adjustment or more service windows
- **Monte Carlo Simulation**: Buffer stock calculation uses Monte Carlo simulation (default 1000 runs), adjustable via --monte-carlo-runs

## Project Structure

```
blood-bank-queue/
├── cmd/           # CLI commands
├── pkg/           # Core libraries
│   ├── queue/     # Queuing theory engine
│   ├── inventory/ # Inventory management
│   ├── data/      # Data loading
│   ├── calculator/# Buffer calculation
│   └── visual/   # Visualization
├── data/          # Sample data
└── templates/     # Templates
```

## Data Format

### Transfusion Request Arrival Records (sample_arrivals.json)

```json
{
  "arrivals": [
    {"timestamp": "2024-01-01T08:00:00Z", "blood_type": "A+", "urgency": "normal"},
    {"timestamp": "2024-01-01T08:15:00Z", "blood_type": "O-", "urgency": "urgent"}
  ]
}
```

### Blood Inventory (sample_inventory.json)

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

## Example Output

```
=== Transfusion Department Queuing Theory Simulation Results ===
Arrival rate λ: 4.00 people/hour
Service rate μ: 1.00 people/hour/window
Number of servers c: 3
System utilization ρ: 1.33

Expected queue length Lq: N/A (system unstable)
Expected waiting time Wq: N/A (system unstable)
Delay probability: 100.00%

⚠️ System overloaded! Consider increasing service windows or reducing arrival rate
```
