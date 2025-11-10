package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
)

func truncateRunes(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	return string(r[:n])
}

// return base name: if any edge case phrase appears in fullName remove it and
// return the remaining last token (e.g. "Dawn Wings Necrozma" -> "Necrozma").
// otherwise return the original fullName.
func baseNameFromEdgeCases(fullName string, edgeCases []string) string {
	fn := strings.TrimSpace(fullName)
	for _, ec := range edgeCases {
		if ec == "" {
			continue
		}
		if strings.Contains(fn, ec) {
			// remove the edge-case phrase (first occurrence) then take last word
			without := strings.TrimSpace(strings.Replace(fn, ec, "", 1))
			parts := strings.Fields(without)
			if len(parts) > 0 {
				return parts[len(parts)-1]
			}
			// fallback: if removing left nothing, return original last token
			parts = strings.Fields(fn)
			if len(parts) > 0 {
				return parts[len(parts)-1]
			}
			return fn
		}
	}
	return fn
}

func lengthOf(s string) int {
	return len([]rune(s))
}

func generateSearchString() {
	raidTag := "sp6"
	searchTag := "pup"
	selectedTiers := []string{"S", "A+", "A"}
	outputFile := "search_string.txt"

	edgeCases := []string{
		"Black",
		"White",
		"Dawn Wings",
		"Dusk Mane",
		"Crowned Sword",
		"Crowned Shield",
		"Sky Forme",
		"Therian Forme",
		"Incarnate Forme",
		"Origin Forme",
	}

	file := flag.String("file", "pokemons.json", "path to pokemons.json")
	includeShadow := flag.Bool("include-shadow", false, "include Shadow qualifier in clauses")
	includeMega := flag.Bool("include-mega", false, "include Mega qualifier in clauses")
	flag.Parse()

	// build quick lookup for tiers
	selected := make(map[string]bool, len(selectedTiers))
	for _, t := range selectedTiers {
		selected[strings.TrimSpace(t)] = true
	}

	data, err := os.ReadFile(*file)
	if err != nil {
		log.Fatalf("read %s: %v", *file, err)
	}

	var pokemons []Pokemon
	if err := json.Unmarshal(data, &pokemons); err != nil {
		log.Fatalf("unmarshal %s: %v", *file, err)
	}

	// common prefix applied once per generated string
	commonPrefix := "!" + raidTag + "&" + searchTag
	commonPrefixShadow := commonPrefix + "&shadow"

	// collectors
	allParts := []string{}
	shadowParts := []string{}
	nonShadowParts := []string{}
	tierParts := make(map[string][]string, len(selectedTiers))

	// dedupe maps per group (use lowercase trimmed name as key)
	seenAll := make(map[string]bool)
	seenShadow := make(map[string]bool)
	seenNonShadow := make(map[string]bool)
	seenPerTier := make(map[string]map[string]bool) // tier -> seen map
	for _, t := range selectedTiers {
		seenPerTier[t] = make(map[string]bool)
	}

	for _, p := range pokemons {
		if strings.TrimSpace(p.Name) == "" {
			continue
		}
		tier := strings.TrimSpace(p.Tier)
		if !selected[tier] {
			continue
		}

		// base name handling and trimming
		nameBase := baseNameFromEdgeCases(p.Name, edgeCases)
		nameTrim := truncateRunes(nameBase, 7)
		nameTrim = strings.TrimSpace(nameTrim)
		if nameTrim == "" {
			continue
		}

		// build per-pokemon qualifier part (without common prefix)
		qualifiers := []string{}
		if p.Shadow && *includeShadow {
			qualifiers = append(qualifiers, "shadow")
		}
		if p.Mega && *includeMega {
			qualifiers = append(qualifiers, "mega")
		}
		qualifierPrefix := ""
		if len(qualifiers) > 0 {
			qualifierPrefix = strings.Join(qualifiers, "&") + "&"
		}
		clause := qualifierPrefix + "+" + nameTrim

		key := strings.ToLower(nameTrim)

		// add to allParts
		if !seenAll[key] {
			allParts = append(allParts, clause)
			seenAll[key] = true
		}

		// shadow / non-shadow
		if p.Shadow {
			if !seenShadow[key] {
				shadowParts = append(shadowParts, clause)
				seenShadow[key] = true
			}
		} else {
			if !seenNonShadow[key] {
				nonShadowParts = append(nonShadowParts, clause)
				seenNonShadow[key] = true
			}
		}

		// per-tier
		if _, ok := seenPerTier[tier]; ok {
			if !seenPerTier[tier][key] {
				tierParts[tier] = append(tierParts[tier], clause)
				seenPerTier[tier][key] = true
			}
		}
	}

	// helper to build final string from parts using a provided prefix
	buildWithPrefix := func(prefix string, parts []string) string {
		if len(parts) == 0 {
			return prefix
		}
		return prefix + "&" + strings.Join(parts, ",")
	}

	// assemble file content with clear labels and lengths
	var sb strings.Builder

	allStr := buildWithPrefix(commonPrefix, allParts)
	shadowStr := buildWithPrefix(commonPrefixShadow, shadowParts)
	nonShadowStr := buildWithPrefix(commonPrefix, nonShadowParts)

	sb.WriteString(fmt.Sprintf("ALL (%d chars):\n", lengthOf(allStr)))
	sb.WriteString(allStr)
	sb.WriteString("\n\n")

	sb.WriteString(fmt.Sprintf("SHADOW (%d chars):\n", lengthOf(shadowStr)))
	sb.WriteString(shadowStr)
	sb.WriteString("\n\n")

	sb.WriteString(fmt.Sprintf("NON-SHADOW (%d chars):\n", lengthOf(nonShadowStr)))
	sb.WriteString(nonShadowStr)
	sb.WriteString("\n\n")

	sb.WriteString("TIERS:\n")
	for _, t := range selectedTiers {
		tStr := buildWithPrefix(commonPrefix, tierParts[t])
		sb.WriteString(fmt.Sprintf("%s (%d chars):\n", t, lengthOf(tStr)))
		sb.WriteString(tStr)
		sb.WriteString("\n")
	}

	if err := os.WriteFile(outputFile, []byte(sb.String()), 0644); err != nil {
		log.Fatalf("write %s: %v", outputFile, err)
	}
}
