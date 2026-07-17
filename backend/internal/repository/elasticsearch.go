package repository

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
	"tunisianet-scraper/internal/models"
	"fmt" // <-- AJOUTEZ CECI
)

func NewESClient() (*elasticsearch.Client, error) {
	cfg := elasticsearch.Config{
		Addresses: []string{"http://elasticsearch:9200"},
	}
	return elasticsearch.NewClient(cfg)
}

func IndexProduct(client *elasticsearch.Client, p models.DBProduct) error {
    // AJOUTEZ CE LOG ICI
    fmt.Printf("DEBUG: Indexing product ID: '%s', Slug: '%s', CreatedAt: %v\n", p.ID, p.Slug, p.CreatedAt)

    data, _ := json.Marshal(p)
    req := esapi.IndexRequest{
        Index:      "products",
        DocumentID: p.Slug,
        Body:       bytes.NewReader(data),
        Refresh:    "true",
    }
    res, err := req.Do(context.Background(), client)
    if err != nil {
        return err
    }
    defer res.Body.Close()
    return nil
}

// SearchProducts effectue une recherche floue (fautes de frappe tolérées)
// mais ne conserve que les résultats dont le score de pertinence est
// au moins à 95% du meilleur résultat trouvé — évite les faux positifs
// sans pour autant exiger une correspondance exacte.
func SearchProducts(client *elasticsearch.Client, query string, from, size int) ([]models.DBProduct, int, error) {
	// On récupère une fenêtre plus large que demandé, car le filtrage par
	// score relatif se fait après coup, côté Go.
	fetchSize := from + size + 100

	var buf bytes.Buffer
	searchQuery := map[string]interface{}{
		"from": 0,
		"size": fetchSize,
		"query": map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":                query,
				"fields":               []string{"name^3", "category"},
				"fuzziness":            "AUTO",
				"prefix_length":        1,    // les 1ers caractères doivent matcher (réduit le bruit)
				"minimum_should_match": "75%", // la majorité des mots-clés doivent être trouvés
			},
		},
	}
	if err := json.NewEncoder(&buf).Encode(searchQuery); err != nil {
		return nil, 0, err
	}

	res, err := client.Search(
		client.Search.WithIndex("products"),
		client.Search.WithBody(&buf),
		client.Search.WithTrackTotalHits(true),
	)
	if err != nil {
		return nil, 0, err
	}
	defer res.Body.Close()

	var r map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&r); err != nil {
		return nil, 0, err
	}

	hitsMap, ok := r["hits"].(map[string]interface{})
	if !ok {
		return nil, 0, nil
	}
	hits, ok := hitsMap["hits"].([]interface{})
	if !ok || len(hits) == 0 {
		return nil, 0, nil
	}

	type scoredProduct struct {
		score   float64
		product models.DBProduct
	}

	scored := make([]scoredProduct, 0, len(hits))
	for _, hit := range hits {
		hitMap, ok := hit.(map[string]interface{})
		if !ok {
			continue
		}
		score, _ := hitMap["_score"].(float64)
		source := hitMap["_source"]
		data, _ := json.Marshal(source)
		var p models.DBProduct
		if err := json.Unmarshal(data, &p); err != nil {
			continue
		}
		scored = append(scored, scoredProduct{score: score, product: p})
	}

	if len(scored) == 0 {
		return nil, 0, nil
	}

	// ES trie déjà par _score décroissant -> le 1er est le meilleur
	maxScore := scored[0].score
	const relevanceThreshold = 0.95 // 👈 ajuste ici si tu veux plus/moins strict

	filtered := make([]models.DBProduct, 0, len(scored))
	for _, s := range scored {
		if maxScore == 0 || s.score >= maxScore*relevanceThreshold {
			filtered = append(filtered, s.product)
		}
	}

	total := len(filtered)

	// Pagination manuelle sur la liste déjà filtrée par pertinence
	if from > total {
		from = total
	}
	end := from + size
	if end > total {
		end = total
	}

	return filtered[from:end], total, nil
}