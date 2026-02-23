package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"

	"github.com/ledongthuc/pdf"
)

type row struct {
	no                    string
	controlNo             string
	company               string
	brandName             string
	productName           string
	model                 string
	coolingCapacityKW     string
	powerWatts            string
	monthlyConsumptionKWH string
	cspf                  string
	starRating            string
	refrigerantType       string
	installationType      string
	refrigerantAmount     string
	gwp                   string
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run main.go <input.pdf> <output.csv>")
		return
	}

	inputPath := os.Args[1]
	outputPath := os.Args[2]

	err := convertPdfToCsv(inputPath, outputPath)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	fmt.Printf("Data successfully exported to %s\n", outputPath)
}

func convertPdfToCsv(inputPath, outputPath string) error {
	f, r, err := pdf.Open(inputPath)
	if err != nil {
		return err
	}
	defer f.Close()

	outputFile, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer outputFile.Close()

	writer := csv.NewWriter(outputFile)
	defer writer.Flush()

	writer.Write([]string{"No", "Control No", "Company", "Brand", "Product Name", "Model No./Code", "Cooling Capacity (kW)", "Power Rating (Watts)", "Monthly Energy Electricity Consumption (kWh)", "Energy Efficiency Rating (CSPF)", "Energy Efficiency Performance Rating", "Refrigerant Used", "Installation Type", "Refrigerant Amount", "GWP"})

	var allLines []string
	totalPage := r.NumPage()
	for pageIndex := 1; pageIndex <= totalPage; pageIndex++ {
		p := r.Page(pageIndex)
		if p.V.IsNull() {
			continue
		}

		content, err := p.GetPlainText(nil)
		if err != nil {
			return err
		}

		lines := strings.Split(content, "\n")
		if len(lines) > 25 {
			lines = lines[25:]
		}
		allLines = append(allLines, lines...)
	}

	records := parseAcuRecords(allLines)
	for _, record := range records {
		writer.Write([]string{
			record.no,
			record.controlNo,
			record.company,
			record.brandName,
			record.productName,
			record.model,
			record.coolingCapacityKW,
			record.powerWatts,
			record.monthlyConsumptionKWH,
			record.cspf,
			record.starRating,
			record.refrigerantType,
			record.installationType,
			record.refrigerantAmount,
			record.gwp,
		})
	}

	return nil
}

func parseAcuRecords(lines []string) []row {
	var records []row
	controlNoRe := regexp.MustCompile(`^ACU-\d+-\d+$`)
	numberRe := regexp.MustCompile(`^\d+$`)
	decimalRe := regexp.MustCompile(`^\d+\.\d+$`)

	type RecordBoundary struct {
		index     int
		no        string
		controlNo string
	}

	var boundaries []RecordBoundary

	for i := 0; i < len(lines)-1; i++ {
		line := strings.TrimSpace(lines[i])
		if numberRe.MatchString(line) {
			nextLine := strings.TrimSpace(lines[i+1])
			if controlNoRe.MatchString(nextLine) {
				boundaries = append(boundaries, RecordBoundary{
					index:     i,
					no:        line,
					controlNo: nextLine,
				})
			}
		}
	}

	for idx := 0; idx < len(boundaries); idx++ {
		boundary := boundaries[idx]
		startIdx := boundary.index + 2

		var endIdx int
		if idx < len(boundaries)-1 {
			endIdx = boundaries[idx+1].index
		} else {
			endIdx = len(lines)
		}

		recordLines := lines[startIdx:endIdx]

		var contentLines []string
		for _, line := range recordLines {
			trimmed := strings.TrimSpace(line)
			if trimmed != "" {
				contentLines = append(contentLines, trimmed)
			}
		}

		if len(contentLines) < 5 {
			continue
		}

		var numericFields []string
		var textFields []string
		var numericStartIdx int = -1

		for i := 0; i < len(contentLines)-4; i++ {
			if decimalRe.MatchString(contentLines[i]) &&
				decimalRe.MatchString(contentLines[i+1]) &&
				decimalRe.MatchString(contentLines[i+2]) &&
				decimalRe.MatchString(contentLines[i+3]) &&
				numberRe.MatchString(contentLines[i+4]) {
				numericFields = contentLines[i : i+5]
				textFields = contentLines[:i]
				numericStartIdx = i
				break
			}
		}

		if numericStartIdx == -1 || len(numericFields) != 5 {
			continue
		}

		company, brand, productName, model := splitCompanyBrandModel(textFields)

		remainingFields := contentLines[numericStartIdx+5:]

		var cleanedFields []string
		for _, field := range remainingFields {
			if len(field) > 80 {
				continue
			}

			fieldUpper := strings.ToUpper(field)

			if fieldUpper == "GWP" {
				continue
			}

			headerKeywords := []string{
				"LIST OF ACTIVE", "CONTROL NO.", "COOLING CAPACITY", "AS OF DECEMBER",
				"BRAND NAME", "PRODUCT NAME", "MODEL NO./CODE", "POWER RATING",
				"CONSUMPTION", "RATING (CSPF)", "PERFORMANCE RATING", "REFRIGERANT USED",
				"ENERGY EFFICIENCY", "NO. COMPANY",
			}

			keywordCount := 0
			for _, keyword := range headerKeywords {
				if strings.Contains(fieldUpper, keyword) {
					keywordCount++
				}
			}

			if keywordCount < 2 {
				cleanedFields = append(cleanedFields, field)
			}
		}

		refrigerantType := ""
		installationType := ""
		refrigerantAmount := ""
		gwp := ""

		if len(cleanedFields) > 0 {
			refrigerantType = cleanedFields[0]
		}
		if len(cleanedFields) > 1 {
			installationType = cleanedFields[1]
		}
		if len(cleanedFields) > 2 {
			var numericValues []string
			for i := 2; i < len(cleanedFields); i++ {
				field := cleanedFields[i]

				if decimalRe.MatchString(field) || numberRe.MatchString(field) {
					numericValues = append(numericValues, field)
				} else {
					installationType += " " + field
				}
			}

			// Last numeric value is always GWP
			if len(numericValues) > 0 {
				gwp = numericValues[len(numericValues)-1]
			}
			// If there are 2+ numeric values, the second-to-last is refrigerant amount
			if len(numericValues) > 1 {
				refrigerantAmount = numericValues[len(numericValues)-2]
			}
		}

		records = append(records, row{
			no:                    boundary.no,
			controlNo:             boundary.controlNo,
			company:               company,
			brandName:             brand,
			productName:           productName,
			model:                 model,
			coolingCapacityKW:     numericFields[0],
			powerWatts:            numericFields[1],
			monthlyConsumptionKWH: numericFields[2],
			cspf:                  numericFields[3],
			starRating:            numericFields[4],
			refrigerantType:       refrigerantType,
			installationType:      strings.TrimSpace(installationType),
			refrigerantAmount:     refrigerantAmount,
			gwp:                   gwp,
		})
	}

	return records
}

func splitCompanyBrandModel(textLines []string) (string, string, string, string) {
	if len(textLines) == 0 {
		return "", "", "", ""
	}

	// Detect which brand is present
	detectedBrand := detectBrand(textLines)

	if detectedBrand != "" {
		return parseBrandSpecific(textLines, detectedBrand)
	}

	// Fallback to generic parsing
	return parseGeneric(textLines)
}

func detectBrand(textLines []string) string {
	// Check for specific brands in priority order
	// Check each line individually to find the brand line (not company name)
	brandPatterns := []string{
		"SAMSUNG", "PANASONIC", "LG", "CONDURA", "CARRIER",
		"PHILIPS", "SUMMIT", "MITSUBISHI", "DAIKIN", "KOPPEL", "SHARP",
		"FUJIDENZO", "WHIRLPOOL", "HAIER", "MIDEA", "TCL",
		"HISENSE", "GREE", "TOSHIBA", "BEKO", "CHIGO",
		"HOMEMATE", "KOLIN", "TOSOT", "MY PREMIER", "DEVANTI",
		"YORK", "ELECTROLUX", "ASTRON", "KELVINATOR",
	}

	// Check each line to find the brand (not as part of company name)
	for _, line := range textLines {
		lineUpper := strings.ToUpper(strings.TrimSpace(line))
		for _, brand := range brandPatterns {
			if lineUpper == brand {
				return brand
			}
		}
	}

	return ""
}

func parseBrandSpecific(textLines []string, brand string) (string, string, string, string) {
	switch brand {
	case "SAMSUNG":
		return parseSamsung(textLines)
	case "PANASONIC":
		return parsePanasonic(textLines)
	case "LG":
		return parseLG(textLines)
	case "CARRIER", "CONDURA", "TOSHIBA", "KELVINATOR":
		return parseCarrier(textLines)
	case "PHILIPS", "SUMMIT":
		return parseMulsons(textLines)
	case "MITSUBISHI":
		return parseMitsubishi(textLines)
	case "HAIER":
		return parseHaier(textLines)
	case "BEKO":
		return parseBeko(textLines)
	case "CHIGO":
		return parseChigo(textLines)
	case "MIDEA":
		return parseMidea(textLines)
	case "ASTRON":
		return parseAstron(textLines)
	case "KOLIN":
		return parseKolin(textLines)
	default:
		return parseGeneric(textLines)
	}
}

// Samsung: Company line contains "SAMSUNG ELECTRONICS", brand is "Samsung"
func parseSamsung(textLines []string) (string, string, string, string) {
	var companyParts []string
	var productParts []string
	var modelParts []string
	brandFound := false
	productFound := false

	for _, line := range textLines {
		lineUpper := strings.ToUpper(line)
		if strings.Contains(lineUpper, "SAMSUNG ELECTRONICS") || strings.Contains(lineUpper, "PHILIPPINES CORPORATION") {
			companyParts = append(companyParts, line)
		} else if lineUpper == "SAMSUNG" && brandFound == false {
			brandFound = true
		} else if brandFound && !productFound {
			// First line after brand is product name (e.g., "Air Conditioner")
			productParts = append(productParts, line)
			productFound = true
		} else if productFound {
			// Rest is model code
			modelParts = append(modelParts, line)
		}
	}

	company := strings.TrimSpace(strings.Join(companyParts, " "))
	productName := strings.TrimSpace(strings.Join(productParts, " "))
	modelCode := strings.TrimSpace(strings.Join(modelParts, " "))
	return company, "Samsung", productName, modelCode
}

// Panasonic: Company line contains "PANASONIC MANUFACTURING", brand is "Panasonic"
func parsePanasonic(textLines []string) (string, string, string, string) {
	var companyParts []string
	var productParts []string
	var modelParts []string
	brandFound := false
	productFound := false

	for _, line := range textLines {
		lineUpper := strings.ToUpper(line)
		if strings.Contains(lineUpper, "PANASONIC MANUFACTURING") || strings.Contains(lineUpper, "PHILIPPINES CORPORATION") || strings.Contains(lineUpper, "HOUSEHOLD APPLIANCES") {
			companyParts = append(companyParts, line)
		} else if lineUpper == "PANASONIC" {
			brandFound = true
		} else if brandFound && !productFound {
			productParts = append(productParts, line)
			productFound = true
		} else if productFound {
			modelParts = append(modelParts, line)
		}
	}

	company := strings.TrimSpace(strings.Join(companyParts, " "))
	productName := strings.TrimSpace(strings.Join(productParts, " "))
	modelCode := strings.TrimSpace(strings.Join(modelParts, " "))
	return company, "Panasonic", productName, modelCode
}

// LG: Similar pattern to Samsung/Panasonic
func parseLG(textLines []string) (string, string, string, string) {
	var companyParts []string
	var productParts []string
	var modelParts []string
	brandFound := false
	productFound := false

	for _, line := range textLines {
		lineUpper := strings.ToUpper(line)
		if strings.Contains(lineUpper, "LG ELECTRONICS") || strings.Contains(lineUpper, "PHILIPPINES") {
			companyParts = append(companyParts, line)
		} else if lineUpper == "LG" {
			brandFound = true
		} else if brandFound && !productFound {
			productParts = append(productParts, line)
			productFound = true
		} else if productFound {
			modelParts = append(modelParts, line)
		}
	}

	company := strings.TrimSpace(strings.Join(companyParts, " "))
	productName := strings.TrimSpace(strings.Join(productParts, " "))
	modelCode := strings.TrimSpace(strings.Join(modelParts, " "))
	return company, "LG", productName, modelCode
}

// joinBrokenLines joins text parts into a single string. If a part ends with "-"
// the next part is appended without a space (PDF line-break artifact); otherwise
// parts are separated by a single space.
func joinBrokenLines(parts []string) string {
	result := ""
	for _, p := range parts {
		if result == "" {
			result = p
		} else if strings.HasSuffix(result, "-") {
			result += p
		} else {
			result += " " + p
		}
	}
	return result
}

// parseCarrier is the entry point for all CCAC (Concepcion Carrier Air Conditioning
// Company) brands. It extracts the company name and brand, then dispatches to the
// appropriate brand-specific sub-parser.
func parseCarrier(textLines []string) (string, string, string, string) {
	var companyParts []string
	var brand string
	var afterBrand []string
	brandFound := false

	for _, line := range textLines {
		lineUpper := strings.ToUpper(strings.TrimSpace(line))
		if strings.Contains(lineUpper, "CONCEPCION") || strings.Contains(lineUpper, "CCAC") {
			companyParts = append(companyParts, strings.TrimSpace(line))
		} else if lineUpper == "CARRIER" || lineUpper == "CONDURA" || lineUpper == "TOSHIBA" || lineUpper == "KELVINATOR" {
			brand = strings.TrimSpace(line)
			brandFound = true
		} else if brandFound {
			afterBrand = append(afterBrand, strings.TrimSpace(line))
		}
	}

	company := strings.TrimSpace(strings.Join(companyParts, " "))

	var productName, modelCode string
	switch strings.ToUpper(brand) {
	case "CARRIER":
		productName, modelCode = parseCCACCarrier(afterBrand)
	case "CONDURA":
		productName, modelCode = parseCCACCondura(afterBrand)
	case "TOSHIBA":
		productName, modelCode = parseCCACToshiba(afterBrand)
	case "KELVINATOR":
		productName, modelCode = parseCCACKelvinator(afterBrand)
	}

	return company, brand, productName, modelCode
}

// parseCCACCarrier splits product name and model code for the Carrier brand.
// Model code starts with WCAR (window type), 42/38 (split type), or 51 (window inverter).
func parseCCACCarrier(afterBrand []string) (string, string) {
	return parseCCACByModelPrefix(afterBrand, func(lineUpper string) bool {
		return strings.HasPrefix(lineUpper, "WCAR") ||
			strings.HasPrefix(lineUpper, "42") ||
			strings.HasPrefix(lineUpper, "38") ||
			strings.HasPrefix(lineUpper, "51")
	})
}

// parseCCACCondura splits product name and model code for the Condura brand.
// Model code starts with WCON (window type) or 42/38 (split type).
func parseCCACCondura(afterBrand []string) (string, string) {
	return parseCCACByModelPrefix(afterBrand, func(lineUpper string) bool {
		return strings.HasPrefix(lineUpper, "WCON") ||
			strings.HasPrefix(lineUpper, "42") ||
			strings.HasPrefix(lineUpper, "38")
	})
}

// parseCCACKelvinator splits product name and model code for the Kelvinator brand.
// Model code starts with WKEL.
func parseCCACKelvinator(afterBrand []string) (string, string) {
	return parseCCACByModelPrefix(afterBrand, func(lineUpper string) bool {
		return strings.HasPrefix(lineUpper, "WKEL")
	})
}

// parseCCACToshiba splits product name and model code for the Toshiba brand.
// The last line is always the clean complete model code; earlier lines may be broken
// model code fragments or an actual product description. When no real product
// description exists (detected when the first preceding line starts with "RAS-"),
// the product name is set equal to the model code.
func parseCCACToshiba(afterBrand []string) (string, string) {
	if len(afterBrand) == 0 {
		return "", ""
	}

	modelCode := afterBrand[len(afterBrand)-1]
	productParts := afterBrand[:len(afterBrand)-1]

	// If the first remaining line starts with the model code prefix the preceding
	// lines are broken fragments, not a product description — use model as product.
	if len(productParts) == 0 || strings.HasPrefix(strings.ToUpper(productParts[0]), "RAS-") {
		return modelCode, modelCode
	}

	return joinBrokenLines(productParts), modelCode
}

// parseCCACByModelPrefix is the common helper for Carrier, Condura, and Kelvinator.
// It scans afterBrand for the first line matching isModelCode, splits there, and
// returns the joined product description and model code.
func parseCCACByModelPrefix(afterBrand []string, isModelCode func(string) bool) (string, string) {
	modelStartIdx := -1
	for i, line := range afterBrand {
		if isModelCode(strings.ToUpper(line)) {
			modelStartIdx = i
			break
		}
	}

	if modelStartIdx == -1 {
		return joinBrokenLines(afterBrand), ""
	}

	productName := joinBrokenLines(afterBrand[:modelStartIdx])
	modelCode := strings.Join(afterBrand[modelStartIdx:], " ")
	return productName, modelCode
}

// Mulsons: Company is "MULSONS TRADING CORPORATION", brands are "PHILIPS" and "SUMMIT".
// PDF structure: company (2 lines) / brand / product description (multiple lines, may have
// broken lines ending in "-") / model code (last line, starts with "PMP" for PHILIPS or "SA-" for SUMMIT).
func parseMulsons(textLines []string) (string, string, string, string) {
	var companyParts []string
	var brand string
	var afterBrand []string
	brandFound := false

	for _, line := range textLines {
		lineUpper := strings.ToUpper(strings.TrimSpace(line))
		if strings.Contains(lineUpper, "MULSONS") || (len(companyParts) > 0 && lineUpper == "CORPORATION") {
			companyParts = append(companyParts, strings.TrimSpace(line))
		} else if lineUpper == "PHILIPS" || lineUpper == "SUMMIT" {
			brand = strings.TrimSpace(line)
			brandFound = true
		} else if brandFound {
			afterBrand = append(afterBrand, strings.TrimSpace(line))
		}
	}

	company := strings.Join(companyParts, " ")

	// Last line after the brand is always the model code; everything before is the product name.
	modelCode := ""
	var productParts []string
	if len(afterBrand) > 0 {
		modelCode = afterBrand[len(afterBrand)-1]
		productParts = afterBrand[:len(afterBrand)-1]
	}

	return company, brand, joinBrokenLines(productParts), modelCode
}

// Mitsubishi Heavy Industries: Company is "Mit-Air, Inc", brand spans three lines:
// "MITSUBISHI" / "HEAVY" / "INDUSTRIES", followed by model code lines where the
// last line is always the clean, complete model code (earlier lines may be broken
// PDF line artifacts or duplicates).
func parseMitsubishi(textLines []string) (string, string, string, string) {
	var companyParts []string
	var brandParts []string
	var modelParts []string
	industriesFound := false

	for _, line := range textLines {
		lineUpper := strings.ToUpper(strings.TrimSpace(line))
		if strings.Contains(lineUpper, "MIT-AIR") {
			companyParts = append(companyParts, line)
		} else if lineUpper == "MITSUBISHI" || lineUpper == "HEAVY" {
			brandParts = append(brandParts, strings.TrimSpace(line))
		} else if lineUpper == "INDUSTRIES" {
			brandParts = append(brandParts, "INDUSTRIES")
			industriesFound = true
		} else if industriesFound {
			modelParts = append(modelParts, strings.TrimSpace(line))
		}
	}

	company := strings.TrimSpace(strings.Join(companyParts, " "))
	brand := strings.Join(brandParts, " ")
	if brand == "" {
		brand = "MITSUBISHI"
	}

	// The last model line is always the clean, complete model code.
	// Earlier lines may be broken continuations of a wrapped PDF line.
	modelCode := ""
	if len(modelParts) > 0 {
		modelCode = modelParts[len(modelParts)-1]
	}

	return company, brand, "", modelCode
}

// Haier: Company contains "Haier Electrical Appliances", brand is "Haier"
func parseHaier(textLines []string) (string, string, string, string) {
	var companyParts []string
	var productParts []string
	var modelParts []string
	brandFound := false
	productFound := false

	for _, line := range textLines {
		lineUpper := strings.ToUpper(line)
		if strings.Contains(lineUpper, "HAIER ELECTRICAL") || strings.Contains(lineUpper, "APPLIANCES PHILIPPINES") {
			companyParts = append(companyParts, line)
		} else if lineUpper == "HAIER" {
			brandFound = true
		} else if brandFound && !productFound {
			productParts = append(productParts, line)
			productFound = true
		} else if productFound {
			modelParts = append(modelParts, line)
		}
	}

	company := strings.TrimSpace(strings.Join(companyParts, " "))
	productName := strings.TrimSpace(strings.Join(productParts, " "))
	modelCode := strings.TrimSpace(strings.Join(modelParts, " "))
	return company, "Haier", productName, modelCode
}

// Beko: Company contains "Beko Pilipinas Corporation", brand is "Beko"
func parseBeko(textLines []string) (string, string, string, string) {
	var companyParts []string
	var productParts []string
	var modelParts []string
	brandFound := false
	productFound := false

	for _, line := range textLines {
		lineUpper := strings.ToUpper(line)
		if strings.Contains(lineUpper, "BEKO PILIPINAS") || strings.Contains(lineUpper, "CORPORATION") {
			companyParts = append(companyParts, line)
		} else if lineUpper == "BEKO" {
			brandFound = true
		} else if brandFound && !productFound {
			productParts = append(productParts, line)
			productFound = true
		} else if productFound {
			modelParts = append(modelParts, line)
		}
	}

	company := strings.TrimSpace(strings.Join(companyParts, " "))
	productName := strings.TrimSpace(strings.Join(productParts, " "))
	modelCode := strings.TrimSpace(strings.Join(modelParts, " "))
	return company, "Beko", productName, modelCode
}

// Chigo: Company contains "CHIGO PHILIPPINES TRADING", brand is "CHIGO"
func parseChigo(textLines []string) (string, string, string, string) {
	var companyParts []string
	var productParts []string
	var modelParts []string
	brandFound := false
	productFound := false

	for _, line := range textLines {
		lineUpper := strings.ToUpper(line)
		if strings.Contains(lineUpper, "CHIGO PHILIPPINES") || strings.Contains(lineUpper, "TRADING CORP") {
			companyParts = append(companyParts, line)
		} else if lineUpper == "CHIGO" {
			brandFound = true
		} else if brandFound && !productFound {
			productParts = append(productParts, line)
			productFound = true
		} else if productFound {
			modelParts = append(modelParts, line)
		}
	}

	company := strings.TrimSpace(strings.Join(companyParts, " "))
	productName := strings.TrimSpace(strings.Join(productParts, " "))
	modelCode := strings.TrimSpace(strings.Join(modelParts, " "))
	return company, "CHIGO", productName, modelCode
}

// Midea: Company is "Concepcion Midea Inc.", brand is "Midea"
func parseMidea(textLines []string) (string, string, string, string) {
	var companyParts []string
	var productParts []string
	var modelParts []string
	brandFound := false
	productFound := false

	for _, line := range textLines {
		lineUpper := strings.ToUpper(line)
		if strings.Contains(lineUpper, "CONCEPCION MIDEA") || strings.Contains(lineUpper, "MIDEA INC") {
			companyParts = append(companyParts, line)
		} else if lineUpper == "MIDEA" {
			brandFound = true
		} else if brandFound && !productFound {
			productParts = append(productParts, line)
			productFound = true
		} else if productFound {
			modelParts = append(modelParts, line)
		}
	}

	company := strings.TrimSpace(strings.Join(companyParts, " "))
	productName := strings.TrimSpace(strings.Join(productParts, " "))
	modelCode := strings.TrimSpace(strings.Join(modelParts, " "))
	return company, "Midea", productName, modelCode
}

// Astron: Company is "G-8 MARKETING, INC.", brand is "ASTRON" (remove duplicates)
func parseAstron(textLines []string) (string, string, string, string) {
	var companyParts []string
	var productParts []string
	var modelParts []string
	brandFound := false
	productFound := false

	for _, line := range textLines {
		lineUpper := strings.ToUpper(line)
		if strings.Contains(lineUpper, "G-8 MARKETING") {
			companyParts = append(companyParts, line)
		} else if strings.Contains(lineUpper, "ASTRON") {
			if !brandFound {
				brandFound = true
			} else if !productFound {
				// Second ASTRON line has model code, extract it
				modelCode := strings.TrimPrefix(line, "ASTRON ")
				productParts = append(productParts, modelCode)
				productFound = true
			} else {
				modelParts = append(modelParts, line)
			}
		} else if brandFound && !productFound {
			productParts = append(productParts, line)
			productFound = true
		} else if productFound {
			modelParts = append(modelParts, line)
		}
	}

	company := strings.TrimSpace(strings.Join(companyParts, " "))
	productName := strings.TrimSpace(strings.Join(productParts, " "))
	modelCode := strings.TrimSpace(strings.Join(modelParts, " "))
	return company, "ASTRON", productName, modelCode
}

// Kolin: Company contains "Kolin Philippines International", brand is "Kolin"
func parseKolin(textLines []string) (string, string, string, string) {
	var companyParts []string
	var productParts []string
	var modelParts []string
	brandFound := false
	productFound := false

	for _, line := range textLines {
		lineUpper := strings.ToUpper(line)
		if strings.Contains(lineUpper, "KOLIN PHILIPPINES") || strings.Contains(lineUpper, "INTERNATIONAL") {
			companyParts = append(companyParts, line)
		} else if strings.Contains(lineUpper, "KOLIN") {
			if !brandFound {
				brandFound = true
			} else if !productFound {
				productParts = append(productParts, line)
				productFound = true
			} else {
				modelParts = append(modelParts, line)
			}
		} else if brandFound && !productFound {
			productParts = append(productParts, line)
			productFound = true
		} else if productFound {
			modelParts = append(modelParts, line)
		}
	}

	company := strings.TrimSpace(strings.Join(companyParts, " "))
	productName := strings.TrimSpace(strings.Join(productParts, " "))
	modelCode := strings.TrimSpace(strings.Join(modelParts, " "))
	return company, "Kolin", productName, modelCode
}

// Generic parser for brands without specific rules
func parseGeneric(textLines []string) (string, string, string, string) {
	if len(textLines) == 0 {
		return "", "", "", ""
	}

	brandIdx := -1
	for i, line := range textLines {
		if isBrandName(line) {
			brandIdx = i
			break
		}
	}

	if brandIdx == -1 {
		return strings.Join(textLines, " "), "", "", ""
	}

	company := strings.Join(textLines[:brandIdx], " ")

	brandEndIdx := brandIdx + 1
	for brandEndIdx < len(textLines) && isBrandName(textLines[brandEndIdx]) {
		brandEndIdx++
	}

	brand := strings.Join(textLines[brandIdx:brandEndIdx], " ")

	productName := ""
	modelCode := ""
	if brandEndIdx < len(textLines) {
		// First line after brand is product name
		if brandEndIdx < len(textLines) {
			productName = textLines[brandEndIdx]
		}
		// Rest is model code
		if brandEndIdx+1 < len(textLines) {
			modelCode = strings.Join(textLines[brandEndIdx+1:], " ")
		}
	}

	return company, brand, productName, modelCode
}

func isBrandName(s string) bool {
	brands := []string{
		"PHILIPS", "Samsung", "Panasonic", "ASTRON", "MITSUBISHI", "LG", "DAIKIN",
		"CARRIER", "Carrier", "KOPPEL", "CONDURA", "Condura", "SHARP", "FUJIDENZO",
		"WHIRLPOOL", "HAIER", "Haier", "MIDEA", "Midea", "TCL", "HISENSE", "GREE",
		"Toshiba", "TOSHIBA", "Beko", "BEKO", "CHIGO", "HOMEMATE", "Kolin",
		"Tosot", "TOSOT", "my Premier", "DEVANTI", "Devanti", "YORK", "York", "ELECTROLUX", "Electrolux",
	}

	sUpper := strings.ToUpper(s)

	for _, brand := range brands {
		brandUpper := strings.ToUpper(brand)
		if sUpper == brandUpper {
			return true
		}
		if strings.HasPrefix(sUpper, brandUpper+" ") {
			return true
		}
	}
	return false
}
