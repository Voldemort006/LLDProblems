Design Hit Counter

Hundreds of users visit webpages of a website simultaneously.

You have to record visit count for each page and return them when required.

- Domains
  - ViewCountRequest{pageEndpoint}
Repo
  ViewCountRepo
  - map[pageEndpoint]int64
  - mu sync.Mutex
  - ReadAll
  - IncrementCounter(endpoint string)
Service
  ViewCountService - ViewCountRepo, PubSubService
  - GetAllViews()
  - AddPageView(endpoint string) - calls PubSubService.Publish
  PubSub Service
  - ch string
  - Publish(endpoint string) - Adds to Channel
  - Consume() continuously reads from channel and write to DB