package repository

import (
	"bytes"
    "context"
    "encoding/json"
    "github.com/elastic/go-elasticsearch/v8"
    "github.com/elastic/go-elasticsearch/v8/esapi"
    "tunisianet-scraper/internal/models"
	
)

func NewESClient() (*elasticsearch.Client, error) {
	cfg := elasticsearch.Config{
		Addresses: []string{"http://elasticsearch:9200"},
	}
	return elasticsearch.NewClient(cfg)
}


func IndexProduct(client *elasticsearch.Client, p models.DBProduct) error {
    data, _ := json.Marshal(p)
    req := esapi.IndexRequest{
        Index:      "products",
        DocumentID: p.Slug, // Utiliser le slug comme ID unique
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