package main

import (
	"log"
	"strconv"
	"strings"

	"github.com/gocolly/colly"
)

type Pokemon struct {
	Name     string   `json:"name"`
	DexID    int      `json:"dex_number,omitempty"`
	Types    []string `json:"types"`
	Tier     string   `json:"tier"`
	Rank     int      `json:"rank"`
	Shadow   bool     `json:"shadow,omitempty"`
	Mega     bool     `json:"mega,omitempty"`
	Primal   bool     `json:"primal,omitempty"`
	Galarian bool     `json:"galarian,omitempty"`
	Alolan   bool     `json:"alolan,omitempty"`
}

func main() {
	// Initialize a new collector
	c := colly.NewCollector(
		// include the db subdomain explicitly
		colly.AllowedDomains("db.pokemongohub.net", "pokemongohub.net"),
		// pretend to be a normal browser
		colly.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
	)

	// debug: log requests/responses so we can see what's happening
	c.OnRequest(func(r *colly.Request) {
		log.Printf("Requesting %s", r.URL.String())
	})
	c.OnResponse(func(r *colly.Response) {
		log.Printf("Response %d from %s, %d bytes", r.StatusCode, r.Request.URL.Host, len(r.Body))
	})
	c.OnError(func(r *colly.Response, err error) {
		log.Printf("request URL: %s failed with response status %d; error: %v", r.Request.URL, r.StatusCode, err)
	})

	var pokemons []Pokemon

	// Article contains the tier header and a list of pokemons inside.
	c.OnHTML("article[class*=\"Card_card__\"]", func(a *colly.HTMLElement) {
		// Tier comes from the article header (e.g. "S Tier" or id "S_TIER")
		tier := strings.TrimSpace(a.ChildText("h1"))
		if tier == "" {
			// fallback to header id
			tier = strings.TrimSpace(a.ChildAttr("h1", "id"))
		}

		if tier != "" {
			// normalize: replace underscores, remove the word "tier" (case-insensitive)
			tier = strings.ReplaceAll(tier, "_", " ")
			parts := strings.Fields(tier)
			newParts := make([]string, 0, len(parts))
			for _, p := range parts {
				if strings.EqualFold(p, "tier") {
					continue
				}
				newParts = append(newParts, p)
			}
			if len(newParts) > 0 {
				// use the first remaining token (e.g. "S" from "S Tier")
				tier = strings.TrimSpace(newParts[0])
			} else {
				tier = ""
			}
		}

		// For each pokemon li inside this article, inherit the tier
		a.ForEach("li[class*=\"best-attackers_gridItem\"]", func(_ int, li *colly.HTMLElement) {
			// Name: prefer the specific anchor, fallback to the anchor text
			name := strings.TrimSpace(li.ChildText("a.PokemonCard_pokemonCard__jxCzI"))
			if name == "" {
				name = strings.TrimSpace(li.ChildText("a"))
			}

			// Detect and remove "Shadow" and "Mega" from the name (case-insensitive) and set flags
			isShadow := false
			isMega := false
			isPrimal := false
			isGalarian := false
			isAlolan := false
			if name != "" {
				fields := strings.Fields(name)
				newFields := make([]string, 0, len(fields))
				for _, f := range fields {
					switch {
					case strings.EqualFold(f, "shadow"):
						isShadow = true
						continue
					case strings.EqualFold(f, "mega"):
						isMega = true
						continue
					case strings.EqualFold(f, "primal"):
						isPrimal = true
						continue
					case strings.EqualFold(f, "galarian"):
						isGalarian = true
						continue
					case strings.EqualFold(f, "alolan"):
						isAlolan = true
						continue
					default:
						newFields = append(newFields, f)
					}
				}
				name = strings.TrimSpace(strings.Join(newFields, " "))
			}

			// Types: collect the title/alt attributes from the type icons
			types := []string{}
			li.ForEach("div[class*=\"best-attackers_inline\"] img", func(_ int, el *colly.HTMLElement) {
				t := strings.TrimSpace(el.Attr("title"))
				if t == "" {
					t = strings.TrimSpace(el.Attr("alt"))
				}
				if t != "" {
					types = append(types, t)
				}
			})

			// Rank: the strong element contains something like "#1" -> extract digits and parse to int
			rankStr := strings.TrimSpace(li.ChildText("strong[class*=\"best-attackers_tierRank\"]"))
			digits := strings.Map(func(r rune) rune {
				if r >= '0' && r <= '9' {
					return r
				}
				return -1
			}, rankStr)
			rankInt := 0
			if digits != "" {
				if v, err := strconv.Atoi(digits); err == nil {
					rankInt = v
				}
			}

			// Detail page link: try to get dex id from the link (e.g. /pokemon/464 or /pokemon/383-Primal)
			href := li.ChildAttr("a.PokemonCard_pokemonCard__jxCzI", "href")
			dexID := 0
			if href != "" {
				// try to extract the dex number from the href without making a request
				if idx := strings.Index(href, "/pokemon/"); idx != -1 {
					seg := href[idx+len("/pokemon/"):]
					// drop any additional path segments or query/fragment
					if j := strings.IndexAny(seg, "/?#"); j != -1 {
						seg = seg[:j]
					}
					// seg examples: "464", "383-Primal", "150-Shadow"
					digits := strings.Map(func(r rune) rune {
						if r >= '0' && r <= '9' {
							return r
						}
						return -1
					}, seg)
					if digits != "" {
						if v, err := strconv.Atoi(digits); err == nil {
							dexID = v
						}
					}
				}
			}

			p := Pokemon{
				Name:     name,
				DexID:    dexID,
				Types:    types,
				Tier:     tier,
				Rank:     rankInt,
				Shadow:   isShadow,
				Mega:     isMega,
				Primal:   isPrimal,
				Galarian: isGalarian,
				Alolan:   isAlolan,
			}
			pokemons = append(pokemons, p)
		})
	})

	// print all pokemons after scraping
	c.OnScraped(func(r *colly.Response) {
		// for _, p := range pokemons {
		// 	fmt.Printf("Name: %s, Types: %v, Tier: %s, Rank: %d, Shadow: %v, Mega: %v\n", p.Name, p.Types, p.Tier, p.Rank, p.Shadow, p.Mega)
		// }

		// write scraped list to JSON file
		if err := writeToJSON("pokemons.json", pokemons); err != nil {
			log.Printf("failed to write JSON: %v", err)
		} else {
			log.Printf("wrote %d pokemons to pokemons.json", len(pokemons))
		}
	})

	// run scraper
	if err := c.Visit("https://db.pokemongohub.net/best/raid-attackers"); err != nil {
		log.Fatal(err)
	}

	// generate search string
	generateSearchString()
}
