package genes

import (
	"uuid"

	"github.com/antonybholmes/go-sys/collections"
	"github.com/antonybholmes/go-sys/db"
)

type (
	GeneSet = struct {
		db.Entity
		Genes []string `json:"genes"`
	}

	// Pathway = struct {
	// 	Id    string           `json:"id"`
	// 	Genes *sys.Set[string] `json:"genes"`
	// 	Name  string           `json:"name"`
	// }

	// Geneset struct {
	// 	db.Entity
	// 	Genes []string `json:"genes"`
	// }

	DatasetInfo struct {
		db.Entity
		Collections []*CollectionInfo `json:"collections"`
	}

	CollectionInfo struct {
		db.Entity
		Count int `json:"genesets"`
	}

	PathwayCollection struct {
		db.Entity
		GeneSets []*GeneSet `json:"genesets"`
	}

	Dataset struct {
		db.Entity
		Collections []*PathwayCollection `json:"collections"`
	}

	PathwayOverlaps struct {
		ValidGenes        collections.Set[string] `json:"-"`
		ValidGeneList     []string                `json:"validGenes"`
		Genes             collections.Set[string] `json:"-"`
		Geneset           string                  `json:"geneset"`
		PathwayGeneCounts []int                   `json:"pathwayGeneCounts"`
		Pathway           []string                `json:"pathway"`
		OverlapGeneCounts []int                   `json:"overlapGeneCounts"`
		KDivK             []float64               `json:"kdivK"`
		PValues           []float64               `json:"pvalues"`
		QValues           []float64               `json:"qvalues"`
		OverlapGeneList   []string                `json:"overlapGeneList"`
		DatasetIdx        []int                   `json:"datasetIdx"`
		Datasets          []string                `json:"datasets"`
		//ValidGeneCount       int              `json:"-"`
		GenesInUniverseCount int `json:"genesInUniverseCount"`
	}
)

const (
	// To match MSigDB though unclear where they got this number
	GenesInUniverse = 42577 //45956

)

// func (geneset Pathway) ToPathway() *Pathway {
// 	p := NewPathway(sys.NanoId(), geneset.Name, geneset.Genes)

// 	return p
// }

func NewDatasetInfo(id int, publicID uuid.UUID, name string) *DatasetInfo {
	var d DatasetInfo

	d.ID = id
	d.PublicID = publicID
	d.Name = name
	d.Collections = make([]*CollectionInfo, 0, 100)

	return &d
}

func NewCollectionInfo(id int, publicID uuid.UUID, name string, count int) *CollectionInfo {
	var c CollectionInfo

	c.ID = id
	c.PublicID = publicID
	c.Name = name
	c.Count = count

	return &c
}

func NewDataset(id int, publicID uuid.UUID, name string) *Dataset {
	var d Dataset

	d.ID = id
	d.PublicID = publicID
	d.Name = name
	d.Collections = make([]*PathwayCollection, 0, 100)

	return &d
}

func NewCollection(id int, publicID uuid.UUID, name string) *PathwayCollection {
	var c PathwayCollection

	c.ID = id
	c.PublicID = publicID
	c.Name = name
	c.GeneSets = make([]*GeneSet, 0, 100)

	return &c
}

func NewGeneSet(id int, publicID uuid.UUID, name string) *GeneSet {
	var p GeneSet

	p.ID = id
	p.PublicID = publicID
	p.Name = name
	p.Genes = make([]string, 0, 100)

	return &p
}

// func (cache *PathwayDBCache) Close() {
// 	for _, db := range cache.cacheMap {
// 		db.Close()
// 	}
// }
