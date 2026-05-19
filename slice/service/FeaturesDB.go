package service

import (
	"math/rand"
	"slice/domain"
	"slice/utils"
	"sync"
)

type FeaturesDB struct {
	Store map[int]*domain.FeatureData
	mutex sync.RWMutex
}

func NewFeaturesDB() *FeaturesDB {
	return &FeaturesDB{
		Store: make(map[int]*domain.FeatureData),
	}
}

func (f *FeaturesDB) AddFeature(name string, value bool) *domain.FeatureData {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	feat := f.CheckIfFeatureExists(name)

	if feat != nil {
		return feat
	}

	id := rand.Int()

	f.Store[id] = &domain.FeatureData{
		Name:  name,
		Value: value,
		Id:    id,
	}

	return f.Store[id]
}

func (f *FeaturesDB) GetFeature(id int) *domain.FeatureData {
	f.mutex.RLock()
	defer f.mutex.RUnlock()

	if f.Store[id] == nil {
		return nil
	}

	return f.Store[id]
}

func (f *FeaturesDB) UpdateFeature(id int, value bool) *domain.FeatureData {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	feat, ok := f.Store[id]
	if !ok {
		return nil
	}

	if feat == nil {
		return nil
	}

	f.Store[id].Value = value

	return f.Store[id]
}

func (f *FeaturesDB) CheckIfFeatureExists(name string) *domain.FeatureData {
	for _, feature := range f.Store {
		if feature.Name == name {
			return feature
		}
	}

	return nil
}

func (f *FeaturesDB) GetSourceName() string {
	return utils.FeaturesDb
}
