package db

import (
	"database/sql"
	"math"
	"strings"
	"sync"
	"uuid"

	pathway "github.com/antonybholmes/go-pathway"
	"github.com/antonybholmes/go-sys"
	"github.com/antonybholmes/go-sys/collections"
	"github.com/antonybholmes/go-sys/db"
	"github.com/antonybholmes/go-sys/log"
	basemath "github.com/antonybholmes/go-sys/math"
)

type (
	PathwayDB struct {
		db   *sql.DB
		file string
	}
)

const (
	DatasetsSql = `SELECT DISTINCT
			d.id,
			d.public_id,
			d.name,
			c.id,
			c.public_id,
			c.name,
			COUNT(gs.id)
		FROM datasets d
		JOIN collections c ON c.dataset_id = d.id
		JOIN genesets gs ON gs.collection_id = c.id
		GROUP BY c.name 
		ORDER BY d.name, c.name`

	// AllGeneSetsSql = `SELECT DISTINCT
	// 	geneset.organization,
	// 	geneset.dataset,
	// 	geneset.name,
	// 	geneset.gene_count,
	// 	geneset.genes
	// 	FROM geneset
	// 	ORDER BY geneset.organization, geneset.dataset, geneset.name`

	CollectionSql = `SELECT 
			c.id, 
			c.public_id, 
			c.name, 
			gs.id,
			gs.public_id,
			gs.name, 
			g.symbol
		FROM collections c
		JOIN genesets gs ON gs.collection_id = c.id
		JOIN geneset_genes gg ON gg.geneset_id = gs.id
		JOIN genes g ON g.id = gg.gene_id 
		WHERE c.public_id = :id
		ORDER BY c.name, gs.name, g.symbol`

	CollectionsSql = `SELECT
			d.id,
			d.public_id,
			d.name,
			c.id, 
			c.public_id, 
			c.name, 
			gs.id,
			gs.public_id,
			gs.name, 
			g.symbol
		FROM datasets d
		JOIN collections c ON c.dataset_id = d.id
		JOIN genesets gs ON gs.collection_id = c.id
		JOIN geneset_genes gg ON gg.geneset_id = gs.id
		JOIN genes g ON g.id = gg.gene_id 
		WHERE c.public_id IN <<IN>>
		ORDER BY d.name, c.name, gs.name, g.symbol`

	GeneSetsSql = `SELECT
			d.id,
			d.public_id,
			d.name,
			c.id, 
			c.public_id, 
			c.name, 
			gs.id,
			gs.public_id,
			gs.name, 
			g.symbol
		FROM datasets d
		JOIN collections c ON c.dataset_id = d.id
		JOIN genesets gs ON gs.collection_id = c.id
		JOIN geneset_genes gg ON gg.geneset_id = gs.id
		JOIN genes g ON g.id = gg.gene_id 
		WHERE gs.public_id IN <<IN>>
		ORDER BY d.name, c.name, gs.name, g.symbol`

	DatasetCollectionsSql = `SELECT
			d.id,
			d.public_id,
			d.name,
			c.id, 
			c.public_id, 
			c.name, 
			gs.id,
			gs.public_id,
			gs.name, 
			g.symbol
		FROM datasets d
		JOIN collections c ON c.dataset_id = d.id
		JOIN genesets gs ON gs.collection_id = c.id
		JOIN geneset_genes gg ON gg.geneset_id = gs.id
		JOIN genes g ON g.id = gg.gene_id 
		WHERE d.id IN <<IN>>
		ORDER BY d.name, c.name, gs.name, g.symbol`

	GenesSql = `SELECT DISTINCT genes.symbol FROM genes ORDER BY genes.symbol`
)

var (
	instance *PathwayDB
	once     sync.Once
)

func Init(file string) {
	once.Do(func() {
		instance = &PathwayDB{
			file: file,
		}
	})

}

func Overlap(testPathway *pathway.GeneSet, datasetIds []string) (*pathway.PathwayOverlaps, error) {
	datasets, err := GetDatasets(datasetIds)

	if err != nil {
		return nil, err
	}

	collections := make([]*pathway.PathwayCollection, 0, len(datasets))

	for _, dataset := range datasets {
		collections = append(collections, dataset.Collections...)
	}

	return overlap(testPathway, collections)
}

func NewPathwayDB(file string) *PathwayDB {

	db := sys.Must(sql.Open(db.Sqlite3DB, file))

	// defer db.Close()

	// genes := sys.NewStringSet()

	// rows := sys.Must(db.Query(GenesSql))

	// defer rows.Close()

	// var gene string

	// for rows.Next() {

	// 	err := rows.Scan(&gene)

	// 	if err != nil {
	// 		log.Fatal().Msgf("cannot read genes")
	// 	}

	// 	genes.Add(gene)
	// }

	// log.Debug().Msgf("Pathway genes: %s %d", file, genes.Len())

	return &PathwayDB{file: file, db: db}
}

func Close() error {
	return instance.db.Close()
}

func GenesList() ([]string, error) {
	genes := make([]string, 0, 20000)

	rows, err := instance.db.Query(GenesSql)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var gene string

	for rows.Next() {
		err := rows.Scan(&gene)

		if err != nil {
			return nil, err
		}

		genes = append(genes, gene)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return genes, nil //pathwaydb.genes.Keys()
}

func Genes() (collections.Set[string], error) {
	genes := collections.NewSet[string]()

	rows, err := instance.db.Query(GenesSql)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var gene string

	for rows.Next() {

		if err := rows.Scan(&gene); err != nil {
			return nil, err
		}

		genes.Add(gene)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return genes, nil //pathwaydb.genes.Keys()
}

func AllDatasetsInfo() ([]*pathway.DatasetInfo, error) {

	rows, err := instance.db.Query(DatasetsSql)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	ret := make([]*pathway.DatasetInfo, 0, 10)

	var datasetId int
	var datasetPublicID uuid.UUID
	var dataset string
	var collectionId int
	var collectionPublicID uuid.UUID
	var collection string
	var count int // pathway count in collection
	currentDataset := ""
	datasetIndex := -1

	for rows.Next() {
		if err := rows.Scan(&datasetId,
			&datasetPublicID,
			&dataset,
			&collectionId,
			&collectionPublicID,
			&collection,
			&count); err != nil {
			return nil, err
		}

		if dataset != currentDataset {
			ret = append(ret, pathway.NewDatasetInfo(datasetId, datasetPublicID, dataset))
			currentDataset = dataset
			datasetIndex++
		}

		cs := pathway.NewCollectionInfo(collectionId, collectionPublicID, collection, count)

		ret[datasetIndex].Collections = append(ret[datasetIndex].Collections, cs)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return ret, nil
}

func GetCollection(id string) (*pathway.PathwayCollection, error) {

	// log.Debug().Msgf("%v", fmt.Sprintf("'%s'", strings.Join(datasets, "','")))

	// args := make([]interface{}, len(datasets))
	// inRHS := make([]string, len(datasets))

	// for i := range inRHS {
	// 	args[i] = datasets[i]
	// 	inRHS[i] = "?"
	// }

	rows, err := instance.db.Query(CollectionSql, sql.Named("id", id))

	if err != nil {
		log.Debug().Msgf("e2 %s", err)
		return nil, err
	}

	defer rows.Close()

	var collection *pathway.PathwayCollection = nil

	var collectionId int
	var collectionPublicID uuid.UUID
	var collectionName string
	var pathwayId int
	var pathwayPublicID uuid.UUID
	var pathwayName string
	var gene string

	for rows.Next() {

		//gene.Taxonomy = tax

		if err := rows.Scan(
			&collectionId,
			&collectionPublicID,
			&collectionName,
			&pathwayId,
			&pathwayPublicID,
			&pathwayName,
			&gene); err != nil {
			return nil, err
		}

		if collection == nil {
			collection = pathway.NewCollection(collectionId, collectionPublicID, collectionName)
		}

		geneSet := pathway.NewGeneSet(pathwayId, pathwayPublicID, pathwayName)

		geneSet.Genes = append(geneSet.Genes, gene)

		collection.GeneSets = append(collection.GeneSets, geneSet)
	}

	//sql := strings.Replace(PATHWAY_SQL, "<in>", strings.Join(inRHS, ","), 1)

	//log.Debug().Msgf("%v %v", sql, args)

	//log.Debug().Msgf("%v", ret)

	if err := rows.Err(); err != nil {
		log.Debug().Msgf("e2 %s", err)
		return nil, err
	}

	return collection, nil
}

// Given the names of datasets, produce objects containing all the
// pathways of those datasets
func GetDatasets(datasets []string) ([]*pathway.Dataset, error) {
	return getGeneSets(DatasetCollectionsSql, datasets)
}

func GetCollections(ids []string) ([]*pathway.Dataset, error) {
	return getGeneSets(CollectionsSql, ids)
}

func GetGeneSets(ids []string) ([]*pathway.Dataset, error) {
	return getGeneSets(GeneSetsSql, ids)
}

func getGeneSets(sql string, ids []string) ([]*pathway.Dataset, error) {

	args := make([]any, len(ids))

	sql = db.MakeInSql(sql, "<<IN>>", ids, &args)

	rows, err := instance.db.Query(sql, args...)

	//log.Debug().Msgf("%v %v", sql, args)

	if err != nil {
		log.Debug().Msgf("e2 %s", err)
		return nil, err
	}

	defer rows.Close()

	var dataset *pathway.Dataset = nil
	var collection *pathway.PathwayCollection = nil
	var geneSet *pathway.GeneSet = nil

	var datasetID int
	var datasetPublicID uuid.UUID
	var datasetName string
	var collectionID int
	var collectionPublicID uuid.UUID
	var collectionName string
	var geneSetId int
	var geneSetPublicID uuid.UUID
	var geneSetName string
	var gene string

	ret := make([]*pathway.Dataset, 0, len(ids))

	for rows.Next() {

		//gene.Taxonomy = tax

		if err := rows.Scan(
			&datasetID,
			&datasetPublicID,
			&datasetName,
			&collectionID,
			&collectionPublicID,
			&collectionName,
			&geneSetId,
			&geneSetPublicID,
			&geneSetName,
			&gene); err != nil {
			return nil, err
		}

		if dataset == nil || dataset.ID != datasetID {
			dataset = pathway.NewDataset(datasetID, datasetPublicID, datasetName)
			ret = append(ret, dataset)
		}

		if collection == nil || collection.ID != collectionID {
			collection = pathway.NewCollection(collectionID, collectionPublicID, collectionName)
			dataset.Collections = append(dataset.Collections, collection)
		}

		if geneSet == nil || geneSet.ID != geneSetId {
			geneSet = pathway.NewGeneSet(geneSetId, geneSetPublicID, geneSetName)
			collection.GeneSets = append(collection.GeneSets, geneSet)
		}

		geneSet.Genes = append(geneSet.Genes, gene)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return ret, nil
}

func NewPathwayOverlaps(geneset *pathway.GeneSet,
	pathwayCollections []*pathway.PathwayCollection) (*pathway.PathwayOverlaps, error) {
	numTests := 0

	collectionNames := make([]string, 0, len(pathwayCollections))

	genes := collections.NewSet[string]()

	for _, collection := range pathwayCollections {
		numTests += len(collection.GeneSets)
		collectionNames = append(collectionNames, collection.Name)

		// all the genes in the datasets we are interested in
		for _, geneSet := range collection.GeneSets {
			genes.ListUpdate(geneSet.Genes)
		}
	}

	// universe of genes
	genes, err := Genes()

	if err != nil {
		return nil, err
	}

	// see which genes in our test pathway we can use
	validGenes := collections.NewSet[string]()

	for _, gene := range geneset.Genes {

		// use the universe of all genes to establish is gene is valid or not
		if genes.Has(gene) {
			validGenes.Add(gene)
		}
	}

	ret := pathway.PathwayOverlaps{
		Geneset:    geneset.Name,
		Datasets:   collectionNames,
		DatasetIdx: make([]int, numTests),
		Pathway:    make([]string, numTests),
		//ValidGeneCount:       len(*usableGenes),
		GenesInUniverseCount: pathway.GenesInUniverse,
		PathwayGeneCounts:    make([]int, numTests),
		OverlapGeneCounts:    make([]int, numTests),
		KDivK:                make([]float64, numTests),
		PValues:              make([]float64, numTests),
		QValues:              make([]float64, numTests),
		//Log10Q:          make([]float64, n),
		OverlapGeneList: make([]string, numTests),
		Genes:           genes,
		ValidGenes:      validGenes,
		ValidGeneList:   validGenes.Keys(),
	}

	return &ret, nil
}

func overlap(geneset *pathway.GeneSet,
	pathwayCollections []*pathway.PathwayCollection) (*pathway.PathwayOverlaps, error) {
	ret, err := NewPathwayOverlaps(geneset, pathwayCollections)

	if err != nil {
		return nil, err
	}

	n := ret.ValidGenes.Len()

	gi := 0
	for ci, collection := range pathwayCollections {
		for _, geneSet := range collection.GeneSets {
			K := len(geneSet.Genes)

			overlappingGenesInPathway := ret.ValidGenes.Intersect(collections.NewSet(geneSet.Genes...))

			//overlappingGenes := make([]string, 0, overlappingGenesInPathway.Len())

			//overlappingGenes = append(overlappingGenes, overlappingGenesInPathway.Keys()...)

			// sort overlapping genes for presentation
			//sort.Strings(overlappingGenes)

			k := len(overlappingGenesInPathway.Keys())

			p := float64(1)

			var kDivK float64 = float64(k) / float64(n)

			if k > 0 {
				p = 1 - basemath.HypGeomCDF(k-1, pathway.GenesInUniverse, K, n)
			}

			//ret.Name[gi] = geneset.Name
			ret.DatasetIdx[gi] = ci
			ret.Pathway[gi] = geneSet.Name
			//ret.TestGenes[gi] = n
			ret.PathwayGeneCounts[gi] = K
			ret.OverlapGeneCounts[gi] = k
			//ret.N[gi] = GENES_IN_UNIVERSE
			ret.PValues[gi] = p
			ret.KDivK[gi] = kDivK
			ret.OverlapGeneList[gi] = strings.Join(overlappingGenesInPathway.Keys(), ",")

			gi++
		}
	}

	// fdr
	idx := collections.Argsort(ret.PValues)

	qn := float64(len(idx))

	orderedIdx := idx[0]
	ret.QValues[orderedIdx] = math.Min(1, math.Max(0, ret.PValues[orderedIdx]*qn))

	for c := 1; c < len(idx); c++ {
		orderedIdx := idx[c]
		rank := float64(c + 1)
		var q float64 = (ret.PValues[orderedIdx] * qn) / rank

		ret.QValues[orderedIdx] = math.Min(
			1,
			math.Max(0, math.Max(ret.QValues[idx[c-1]], q)),
		)

	}

	return ret, nil
}
