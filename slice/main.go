package main

import (
	"slice/service"
	"slice/utils"
)

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {
	//TIP <p>Press <shortcut actionId="ShowIntentionActions"/> when your caret is at the underlined text
	// to see how GoLand suggests fixing the warning.</p><p>Alternatively, if available, click the lightbulb to view possible fixes.</p>
	featuresLookup := service.NewFeaturesLookup(4)

	featuresLookup.RefreshFeature()

	service.NewFeatureOrchestrator(
		[]string{utils.FeaturesDb},
		featuresLookup,
	)

	//f := featuresOrchestrator.AddFeatureToSource(
	//	"USER_PROFILE",
	//	true,
	//	dataSource,
	//)
	//
	//if f == nil {
	//	panic("Failed to create feature orchestrator")
	//}
	//
	//featuresOrchestrator.SyncFeature(f.Id, dataSource, 5000)
	//
	//fmt.Printf("this is feature: %+v\n", featuresOrchestrator.LookupFeature(f.Id).Data.Value)
	//
	//featuresOrchestrator.UpdateFeatureInSource(f.Id, dataSource, false)
	//
	//time.Sleep(5 * time.Second)
	//
	//fmt.Printf("this is feature 2: %+v\n", featuresOrchestrator.LookupFeature(f.Id).Data.Value)

}
