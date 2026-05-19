package domain

type FeatureMeta struct {
	Data            *FeatureData
	RefreshInterval int64
	DataSource      IFeatureDataStore
	LastRefreshedAt int64
}
