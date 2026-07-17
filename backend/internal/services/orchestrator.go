package services

import (
	"fmt"
	"log"
	"sync"
	"strings"
    "unicode"
    "golang.org/x/text/runes"
    "golang.org/x/text/transform"
    "golang.org/x/text/unicode/norm"

	"tunisianet-scraper/internal/models"
	"tunisianet-scraper/internal/repository"
	"tunisianet-scraper/scraper"
	// AJOUTEZ CETTE LIGNE :
    "github.com/elastic/go-elasticsearch/v8"
)

// Orchestrator drives one full "run once" scraping pass across all sources
// and persists everything it finds. It is triggered by the admin backoffice.
type Orchestrator struct {
	productRepo *repository.ProductRepository
	runRepo     *repository.ScrapeRunRepository
	esClient    *elasticsearch.Client // <--- Ajoutez ceci

	mu      sync.Mutex
	running bool
}

// Mettez à jour le constructeur
func NewOrchestrator(productRepo *repository.ProductRepository, runRepo *repository.ScrapeRunRepository, esClient *elasticsearch.Client) *Orchestrator {
    return &Orchestrator{
        productRepo: productRepo, 
        runRepo:     runRepo,
        esClient:    esClient,
    }
}

func (o *Orchestrator) IsRunning() bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.running
}

// StartFullScrape kicks off a background scrape of all three sources, every
// category, every page. It returns immediately with the new run's id; the
// admin UI polls GET /api/admin/scrape/status to follow progress.
func (o *Orchestrator) StartFullScrape() (int, error) {
	o.mu.Lock()
	if o.running {
		o.mu.Unlock()
		return 0, fmt.Errorf("a scrape is already running")
	}
	o.running = true
	o.mu.Unlock()

	runID, err := o.runRepo.Create()
	if err != nil {
		o.mu.Lock()
		o.running = false
		o.mu.Unlock()
		return 0, err
	}

	go o.runFullScrape(runID)

	return runID, nil
}

func (o *Orchestrator) runFullScrape(runID int) {
	defer func() {
		o.mu.Lock()
		o.running = false
		o.mu.Unlock()
	}()

	log.Printf("[orchestrator] run %d starting", runID)

	var wg sync.WaitGroup
	var wikiCount, tunisianetCount, mytekCount, scoopCount int

	wg.Add(4)

	go func() {
		defer wg.Done()
		wikiCount = o.scrapeSourceStreaming(runID, "wiki", scraper.ScrapeAllWikiWithCallback)
	}()

	go func() {
		defer wg.Done()
		tunisianetCount = o.scrapeSourceStreaming(runID, "tunisianet", scraper.ScrapeAllTunisianetWithCallback)
	}()

	go func() {
		defer wg.Done()
		mytekCount = o.scrapeSourceStreaming(runID, "mytek", scraper.ScrapeAllMytekWithCallback)
	}()

	go func() {
		defer wg.Done()
		scoopCount = o.scrapeSourceStreaming(runID, "scoop", scraper.ScrapeAllScoopWithCallback)
	}()

	wg.Wait()

	if err := o.runRepo.Complete(runID, wikiCount, tunisianetCount, mytekCount, scoopCount); err != nil {
		log.Printf("[orchestrator] run %d: failed to mark complete: %v", runID, err)
		return
	}
	log.Printf("[orchestrator] run %d complete: wiki=%d tunisianet=%d mytek=%d scoop=%d",
		runID, wikiCount, tunisianetCount, mytekCount, scoopCount)
}

// scrapeSourceStreaming runs a streaming scrape: onBatch is called after every
// page or category batch, and products are upserted immediately so the DB
// populates in real-time rather than at the very end.
func (o *Orchestrator) scrapeSourceStreaming(runID int, source string, fn func(onBatch func([]models.Product))) int {
	log.Printf("[orchestrator] source=%s starting", source)
	saved := 0
	fn(func(batch []models.Product) {
		for _, item := range batch {
			dbProduct := toDBProduct(source, item)

			// 1. Sauvegarde BD
			if err := o.productRepo.Upsert(dbProduct); err != nil {
				log.Printf("[orchestrator] source=%s: failed to save %q: %v", source, item.Name, err)
				continue
			}

			// 2. Indexation Elasticsearch asynchrone
			go func(p models.DBProduct) {
				if err := repository.IndexProduct(o.esClient, p); err != nil {
					log.Printf("[orchestrator] source=%s: erreur indexation ES pour %q: %v", source, p.Name, err)
				}
			}(dbProduct) // Important : on passe dbProduct en argument pour éviter les problèmes de capture de variable

			saved++
		}
		
		log.Printf("[orchestrator] source=%s: +%d products (total saved so far: %d)", source, len(batch), saved)
		
		if err := o.runRepo.UpdateProgress(runID, source, saved); err != nil {
			log.Printf("[orchestrator] run %d: failed to update progress: %v", runID, err)
		}
	})
	
	log.Printf("[orchestrator] source=%s done: saved %d products total", source, saved)
	return saved
}

// scrapeSource is kept for backwards-compat but is no longer used by the main flow.
func (o *Orchestrator) scrapeSource(source string, fn func() ([]models.Product, error)) int {
	log.Printf("[orchestrator] source=%s starting (legacy)", source)
	items, err := fn()
	if err != nil {
		log.Printf("[orchestrator] source=%s returned error: %v", source, err)
	}

	saved := 0
	for _, item := range items {
		dbProduct := toDBProduct(source, item)
		if err := o.productRepo.Upsert(dbProduct); err != nil {
			log.Printf("[orchestrator] source=%s: failed to save %q: %v", source, item.Name, err)
			continue
		}
		saved++
	}
	log.Printf("[orchestrator] source=%s done: saved %d/%d products", source, saved, len(items))
	return saved
}

func toDBProduct(source string, p models.Product) models.DBProduct {
	return models.DBProduct{
		Source:       source,
		SourceID:     p.ID,
		// Appliquez la normalisation ici
        Name:         normalizeName(p.Name),
		Slug:         repository.Slugify(p.Name) + "-" + source,
		PriceRaw:     p.Price,
		PriceNumeric: repository.ParsePrice(p.Price),
		ImageURL:     p.Image,
		ProductURL:   p.URL,
		Category:     p.Category,
		InStock:      p.InStock,
	}
}



func normalizeName(s string) string {
    // 1. Conversion en minuscule
    s = strings.ToLower(s)

    // 2. Suppression des accents
    t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
    s, _, _ = transform.String(t, s)

    // 3. Remplacer les caractères spéciaux par des espaces (garder lettres et chiffres)
    var sb strings.Builder
    for _, r := range s {
        if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsSpace(r) {
            sb.WriteRune(r)
        } else {
            sb.WriteRune(' ') // Remplacer le caractère spécial par un espace
        }
    }
    
    // 4. Nettoyage des espaces multiples
    return strings.Join(strings.Fields(sb.String()), " ")
}