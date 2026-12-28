package main

func waitForDBs(numDBs int, dbChan chan struct{}) {
	for range numDBs {
		<-dbChan
	}
}
