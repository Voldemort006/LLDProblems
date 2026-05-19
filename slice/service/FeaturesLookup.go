package service

import (
	"fmt"
	"slice/domain"
	"sync"
	"time"
)

type FeaturesLookup struct {
	Store   map[int]*domain.FeatureMeta
	mutex   sync.RWMutex
	threads int
	ch      chan *domain.FeatureMeta
}

func NewFeaturesLookup(noOfThreads int) *FeaturesLookup {
	return &FeaturesLookup{
		Store:   make(map[int]*domain.FeatureMeta),
		threads: noOfThreads,
		ch:      make(chan *domain.FeatureMeta, 10000),
	}
}

func (fl *FeaturesLookup) AddFeature(data *domain.FeatureData, refreshInterval int64, dataSource domain.IFeatureDataStore) *domain.FeatureMeta {
	meta := &domain.FeatureMeta{
		Data:            data,
		RefreshInterval: refreshInterval,
		DataSource:      dataSource,
		LastRefreshedAt: time.Now().Unix(),
	}

	fl.mutex.Lock()

	fl.Store[data.Id] = meta

	fl.mutex.Unlock()

	fl.ch <- meta

	return meta
}

func (fl *FeaturesLookup) GetFeature(id int) *domain.FeatureMeta {
	fl.mutex.RLock()

	meta, ok := fl.Store[id]
	if !ok || meta == nil {
		fl.mutex.RUnlock()
		return nil
	}

	if time.Now().Unix()-meta.LastRefreshedAt <= meta.RefreshInterval {
		fl.mutex.RUnlock()
		return meta
	}

	fl.mutex.RUnlock()

	return fl.ForceRefresh(meta)
}

func (fl *FeaturesLookup) Delete(id int) {
	fl.mutex.Lock()
	defer fl.mutex.Unlock()

	delete(fl.Store, id)
}

func (fl *FeaturesLookup) ForceRefresh(meta *domain.FeatureMeta) *domain.FeatureMeta {
	updatedData := meta.DataSource.GetFeature(meta.Data.Id)

	currTime := time.Now().Unix()

	fl.mutex.Lock()
	defer fl.mutex.Unlock()

	currMeta, ok := fl.Store[meta.Data.Id]

	// if data is not in cache, then ignore. This key is not meant to track
	if !ok || currMeta == nil {
		return nil
	}

	if currMeta.LastRefreshedAt > meta.LastRefreshedAt {
		return currMeta
	}

	if updatedData == nil {
		fl.Delete(meta.Data.Id)
		return nil
	}

	fl.Store[meta.Data.Id] = &domain.FeatureMeta{
		Data:            updatedData,
		RefreshInterval: currMeta.RefreshInterval,
		DataSource:      currMeta.DataSource,
		LastRefreshedAt: currTime,
	}

	return fl.Store[meta.Data.Id]
}

func (fl *FeaturesLookup) UpdateFeature(id int, value bool) (*domain.FeatureMeta, error) {
	fl.mutex.Lock()
	defer fl.mutex.Unlock()

	f, ok := fl.Store[id]
	if !ok {
		return nil, fmt.Errorf("no feature found with id: %d", id)
	}

	updatedMeta := &domain.FeatureMeta{
		Data: &domain.FeatureData{
			Name:  f.Data.Name,
			Id:    f.Data.Id,
			Value: value,
		},
		LastRefreshedAt: time.Now().Unix(),
		RefreshInterval: f.RefreshInterval,
		DataSource:      f.DataSource,
	}

	fl.Store[id] = updatedMeta

	return fl.Store[id], nil
}

func (fl *FeaturesLookup) RefreshFeature() {
	for i := 0; i < fl.threads; i++ {
		go func(workerId int) {
			for d := range fl.ch {
				if d == nil {
					continue
				}

				fl.ForceRefresh(d)

				go func(meta *domain.FeatureMeta) {
					time.Sleep(time.Duration(meta.RefreshInterval) * time.Second)
					fl.ch <- d
				}(d)
			}
		}(i)
	}
}
