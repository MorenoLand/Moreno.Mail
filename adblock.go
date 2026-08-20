package main

import (
	_ "embed"
	"net/url"
	"strings"
	"sync"

	"github.com/AdguardTeam/urlfilter"
	"github.com/AdguardTeam/urlfilter/filterlist"
	"github.com/AdguardTeam/urlfilter/rules"
)

//go:embed filters/easylist.txt
var easyList string

//go:embed filters/easyprivacy.txt
var easyPrivacy string

var cosmetic struct {
	once   sync.Once
	engine *urlfilter.CosmeticEngine
}

func cosmeticCSS(page string) string {
	parsed, err := url.Parse(page)
	if err != nil || parsed.Hostname() == "" {
		return ""
	}
	cosmetic.once.Do(func() {
		storage, err := filterlist.NewRuleStorage([]filterlist.Interface{
			filterlist.NewString(&filterlist.StringConfig{RulesText: easyList, ID: rules.ListID(1)}),
			filterlist.NewString(&filterlist.StringConfig{RulesText: easyPrivacy, ID: rules.ListID(2)}),
		})
		if err != nil {
			panic(err)
		}
		cosmetic.engine = urlfilter.NewCosmeticEngine(storage)
	})
	result := cosmetic.engine.Match(strings.ToLower(parsed.Hostname()), true, true, true)
	selectors := append(result.ElementHiding.Generic, result.ElementHiding.Specific...)
	if len(selectors) == 0 {
		return ""
	}
	var builder strings.Builder
	seen := make(map[string]struct{}, len(selectors))
	for _, selector := range selectors {
		if _, ok := seen[selector]; ok {
			continue
		}
		seen[selector] = struct{}{}
		builder.WriteString(selector)
		builder.WriteString("{display:none!important}\n")
	}
	return builder.String()
}

func injectedScript(string) string {
	return ""
}
