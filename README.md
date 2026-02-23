# PELP ACU Parser

A CLI tool that parses the Department of Energy (DOE) Philippine Energy Labeling Program (PELP) registered Air Conditioner (ACU) PDF into a structured CSV file for easy ingestion into a relational database.

## Usage

```bash
go run main.go <input.pdf> <output.csv>
```

Or build first:

```bash
go build -o acu-parser
./acu-parser <input.pdf> <output.csv>
```

**Example:**

```bash
./acu-parser registered-acu-as-of-dec-31-2025.pdf output.csv
```

## Output

The CSV contains one row per registered ACU with the following columns:

| Column | Description |
|---|---|
| No | Row number |
| Control No | DOE control number (e.g. `ACU-001-2024`) |
| Company | Registered company name |
| Brand | Brand name |
| Product Name | Product description |
| Model No./Code | Model number or code |
| Cooling Capacity (kW) | Cooling capacity in kilowatts |
| Power Rating (Watts) | Power input in watts |
| Monthly Energy Electricity Consumption (kWh) | Estimated monthly energy consumption |
| Energy Efficiency Rating (CSPF) | Cooling Seasonal Performance Factor |
| Energy Efficiency Performance Rating | Star rating (1–5) |
| Refrigerant Used | Refrigerant type (e.g. `R-32`, `R-410A`) |
| Installation Type | Window or split type |
| Refrigerant Amount | Refrigerant charge amount |
| GWP | Global Warming Potential of the refrigerant |

## Requirements

- Go 1.21+

## Dependencies

- [`github.com/ledongthuc/pdf`](https://github.com/ledongthuc/pdf) — PDF text extraction