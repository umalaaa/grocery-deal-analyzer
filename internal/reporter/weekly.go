package reporter

import (
	"bytes"
	"fmt"
	"html/template"
	"time"

	"github.com/umalaaa/grocery-deal-analyzer/internal/analyzer"
	"github.com/umalaaa/grocery-deal-analyzer/internal/storage"
)

type WeeklyInput struct {
	GeneratedAt time.Time
	ValidFrom   time.Time
	ValidTo     time.Time
	StoreCount  int
	DealCount   int
	Summaries   []analyzer.DealSummary
	Highlights  []string
}

func BuildWeeklyReport(input WeeklyInput) (storage.Report, error) {
	content, err := renderWeeklyTemplate(input)
	if err != nil {
		return storage.Report{}, err
	}
	report := storage.Report{
		Title:       fmt.Sprintf("Weekly Grocery Deals (%s - %s)", input.ValidFrom.Format("2006-01-02"), input.ValidTo.Format("2006-01-02")),
		Period:      fmt.Sprintf("%s to %s", input.ValidFrom.Format("2006-01-02"), input.ValidTo.Format("2006-01-02")),
		GeneratedAt: input.GeneratedAt,
		Highlights:  input.Highlights,
		Body:        content,
	}
	return report, nil
}

func renderWeeklyTemplate(input WeeklyInput) (string, error) {
	tmpl, err := template.New("weekly").Parse(weeklyTemplate)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, input); err != nil {
		return "", err
	}
	return buf.String(), nil
}

const weeklyTemplate = `# Weekly Grocery Deals / 每周超市优惠

Generated / 生成日期: {{ .GeneratedAt.Format "2006-01-02" }}

- Stores scanned / 覆盖门店: {{ .StoreCount }}
- Deals found / 优惠数量: {{ .DealCount }}

{{- if .Highlights }}
## Highlights / 亮点
{{- range .Highlights }}
- {{ . }}
{{- end }}
{{ end }}

## Best Prices By Product / 各商品最低价
{{- range .Summaries }}
- **{{ .Name }}** ({{ .Category }} {{ .Unit }}): ${{ printf "%.2f" .Lowest.Price }} at {{ .Lowest.Store }}
{{- end }}
`
