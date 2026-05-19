package domain

type FeatureData struct {
	Id    int
	Name  string
	Value bool
}

type IFeatureDataStore interface {
	AddFeature(Name string, Value bool) *FeatureData
	GetFeature(id int) *FeatureData
	UpdateFeature(id int, value bool) *FeatureData
	GetSourceName() string
}
