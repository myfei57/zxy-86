package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"uhtline/internal/store"
)

type Server struct {
	plant   *Plant
	webRoot string
}

func NewServer(s *store.Store, webRoot string) *Server {
	return &Server{plant: NewPlantWithStore(s), webRoot: webRoot}
}

func (srv *Server) Handler() http.Handler {
	r := chi.NewRouter()
	r.Get(routeHealth, healthHandler)
	r.Get(routeState, stateHandler(srv.plant))
	r.Post(routeRamp, opHandler(srv.plant, srv.plant.RunRampProfile))
	r.Post(routeConfirm, opHandler(srv.plant, srv.plant.RunConfirm))
	r.Post(routeFill, opHandler(srv.plant, srv.plant.RunFillCheck))
	r.Post(routeCipStart, opHandler(srv.plant, srv.plant.RunWashCycle))
	r.Post(routeHoldReset, opHandler(srv.plant, srv.plant.RunHoldRecovery))
	r.Post(routeStop, opHandler(srv.plant, srv.plant.RunStopSequence))
	r.Post(routeEmergency, opHandler(srv.plant, srv.plant.RunEmergencyStop))
	r.Post(routeShutdown, opHandler(srv.plant, srv.plant.RunShutdown))
	r.Post(routeSwap, opHandler(srv.plant, srv.plant.RunSensorSwap))
	r.Post(routeRecal, opHandler(srv.plant, srv.plant.RunRecalibration))
	r.Post(routeRecover, opHandler(srv.plant, srv.plant.RunAlarmRecovery))
	r.Post(routeInlet, opHandler(srv.plant, srv.plant.RunPressureRecovery))
	r.Post(routeMaintain, opHandler(srv.plant, srv.plant.Maintain))
	r.Get(routeTelemetry, telemetryHandler(srv.plant))
	r.Get(routeEvents, eventsHandler(srv.plant))
	r.Get(routeAlarms, alarmsHandler(srv.plant))
	r.Get(routeReport, reportHandler(srv.plant))
	r.Get(routeAudit, auditHandler(srv.plant))
	r.Get(routeSummary, summaryHandler(srv.plant))
	r.Get(routeHistory, historyHandler(srv.plant))
	r.Get(routeSimulate, simulateHandler(srv.plant))
	r.Get(routeSelfTest, selfTestHandler(srv.plant))
	r.Get(routeVersion, versionHandler(srv.plant))
	r.Get("/", srv.pageHandler("index.html"))
	r.Get("/uht", srv.pageHandler("uht.html"))
	r.Get("/tanks", srv.pageHandler("tanks.html"))
	r.Get("/cleaning", srv.pageHandler("cleaning.html"))
	r.Get("/alarms", srv.pageHandler("alarms.html"))
	r.Get("/assets/*", srv.assetsHandler())
	return r
}
