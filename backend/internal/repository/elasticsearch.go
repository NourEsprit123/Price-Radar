package repository

import (
    "bytes"
    "context"
    "encoding/json"
    "github.com/elastic/go-elasticsearch/v8"
    "github.com/elastic/go-elasticsearch/v8/esapi"
    "tunisianet-scraper/internal/models"
)

// 1. Initialisation du client
func NewESClient() (*elasticsearch.Client, error) {
    cfg := elasticsearch.Config{
        Addresses: []string{"http://elasticsearch:9200"},
    }
    return elasticsearch.NewClient(cfg)
}

// 2. Indexation (Utilisée par votre Orchestrator)
func IndexProduct(client *elasticsearch.Client, p models.DBProduct) error {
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

// 3. Recherche (Utilisée par votre ProductHandler)
func SearchProducts(client *elasticsearch.Client, query string, from, size int) ([]models.DBProduct, int, error) {
    var buf bytes.Buffer
    searchQuery := map[string]interface{}{
        "from": from,
        "size": size,
        "query": map[string]interface{}{
            "multi_match": map[string]interface{}{
                "query":     query,
                "fields":    []string{"name^3", "category"},
                "fuzziness": "AUTO",
            },
        },
    }
    json.NewEncoder(&buf).Encode(searchQuery)

    res, err := client.Search(
        client.Search.WithIndex("products"),
        client.Search.WithBody(&buf),
        client.Search.WithTrackTotalHits(true),
    )
    if err != nil { return nil, 0, err }
    defer res.Body.Close()

    var r map[string]interface{}
    if err := json.NewDecoder(res.Body).Decode(&r); err != nil { return nil, 0, err }

    // Extraction sécurisée des données
    hitsMap := r["hits"].(map[string]interface{})
    total := int(hitsMap["total"].(map[string]interface{})["value"].(float64))
    hits := hitsMap["hits"].([]interface{})
    
    var products []models.DBProduct
    for _, hit := range hits {
        source := hit.(map[string]interface{})["_source"]
        data, _ := json.Marshal(source)
        var p models.DBProduct
        json.Unmarshal(data, &p)
        products = append(products, p)
    }
    return products, total, nil
}