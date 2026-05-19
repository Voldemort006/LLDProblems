Implement a concurrent in memory feature flag system.
where each feature might have a different refresh interval.
There might be different sources for flags (all exclusive).

Requirements
1. Users should be able to add a feature flag into the db.
2. Users should be able to sync feature flag to in memory map from db.
3. Users should be able to specify the refresh interval.
4. Users should be able to fetch the value of feature flag from in-memory map.

NFR
1. System should be able to return the value of feature flag from in-memory store with
low latency(<10ms)
2. System should be able to handle concurrent read and write requests on in-memory map.
3. System should be extensible to fetch value of feature flags from any external source.
4. System should serve stale value of feature flag from in-memory map while refreshing.
5. System should handle errors properly.

Entities
1. FeatureData
    - id
    - name
    - value
2. FeatureMeta
    - id
    - name
    - value
    - refreshInterval
    - store IFeatureDataStore

Services
1. FeaturesDB implements IFeatureDataStore
2. FeaturesLookup
3. FeatureOrchestrator
4. IFeatureDataStore

APIs
1. AddFeature(name, value, IFeatureDataStore) -> FeatureData
2. SyncFeature(id, IFeatureDataStore, refreshInterval) -> FeatureMeta
3. LookupFeature(id) -> err, FeatureMeta


Notification
 - id
 - message
 - createdAt
 - channels
 - sendAt

NotificationScheduler
   - id
   - notificationId
   - idempotencyKey(id_channel)
   - channel
   - status(ATTEMPTING/FAILED/SUCCEDED)
   - retries
   - sentAt






