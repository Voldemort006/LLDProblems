package service

import (
	"fmt"
	"slice/domain"
	"sync"
)

var (
	FeatureOrchestratorInstance *FeatureOrchestrator
	mu                          sync.Mutex
)

type FeatureOrchestrator struct {
	DataSources    map[string]domain.IFeatureDataStore
	FeaturesLookup *FeaturesLookup
}

func NewFeatureOrchestrator(
	sources []string,
	featuresLookup *FeaturesLookup,
) *FeatureOrchestrator {
	mu.Lock()
	defer mu.Unlock()

	if FeatureOrchestratorInstance != nil {
		return FeatureOrchestratorInstance
	}

	sourcesMap := make(map[string]domain.IFeatureDataStore)

	for _, source := range sources {
		s := getSource(source)
		sourcesMap[s.GetSourceName()] = s
	}

	FeatureOrchestratorInstance = &FeatureOrchestrator{
		DataSources:    sourcesMap,
		FeaturesLookup: featuresLookup,
	}

	return FeatureOrchestratorInstance
}

func getSource(sourceName string) domain.IFeatureDataStore {
	switch sourceName {
	case "FEATURES_DB":
		return NewFeaturesDB()
	default:
		panic("Unknown source name: " + sourceName)
	}
}

func (f *FeatureOrchestrator) AddFeatureToSource(featureName string, value bool, sourceName string) *domain.FeatureData {
	source := f.checkIfSourceExists(sourceName)

	if source == nil {
		fmt.Printf("no such source %s exists\n", source)
		return nil
	}

	return source.AddFeature(featureName, value)
}

func (f *FeatureOrchestrator) SyncFeature(id int, sourceName string, refreshInterval int64) *domain.FeatureMeta {
	source := f.checkIfSourceExists(sourceName)

	if source == nil {
		fmt.Printf("no such source %s exists\n", sourceName)
		return nil
	}

	feature := source.GetFeature(id)

	if feature == nil {
		fmt.Printf("no such source %s exists\n", source)
		return nil
	}

	return f.FeaturesLookup.AddFeature(feature, refreshInterval, source)
}

func (f *FeatureOrchestrator) LookupFeature(id int) *domain.FeatureMeta {
	return f.FeaturesLookup.GetFeature(id)
}

func (f *FeatureOrchestrator) UpdateFeatureInSource(id int, sourceName string, updatedVal bool) *domain.FeatureData {
	source := f.checkIfSourceExists(sourceName)

	if source == nil {
		fmt.Printf("no such source %s exists\n", source)
		return nil
	}

	return source.UpdateFeature(id, updatedVal)
}

func (f *FeatureOrchestrator) checkIfSourceExists(sourceName string) domain.IFeatureDataStore {
	source, ok := f.DataSources[sourceName]
	if !ok {
		return nil
	}

	return source
}
