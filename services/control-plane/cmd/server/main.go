package main
import ("log"; "net/http"; "ums-mdm/control-plane/internal/config"; "ums-mdm/control-plane/internal/dispatcher"; "ums-mdm/control-plane/internal/gateway"; "ums-mdm/control-plane/internal/observability"; "ums-mdm/control-plane/internal/reconciler"; "ums-mdm/control-plane/internal/store")
func main(){
	logger:=observability.New(); cfg:=config.Load()
	s:=store.New(); rec:=reconciler.New(cfg.SigningKey); disp:=dispatcher.New(s, cfg.SigningKey); h:=gateway.New(s, rec, disp, cfg)
	mux:=http.NewServeMux()
	mux.HandleFunc("POST /v1/policies", h.PublishPolicy)
	mux.HandleFunc("POST /v1/devices", h.Enroll)
	mux.HandleFunc("GET /v1/devices/", h.GetDevice)
	mux.HandleFunc("POST /v1/devices/", func(w http.ResponseWriter, r *http.Request){
		if len(r.URL.Path)>0 {
			switch {
			case len(r.URL.Path)>=5 && r.URL.Path[len(r.URL.Path)-5:]=="/poll": h.Poll(w,r); return
			case len(r.URL.Path)>=4 && r.URL.Path[len(r.URL.Path)-4:]=="/ack": h.Ack(w,r); return
			case len(r.URL.Path)>=7 && r.URL.Path[len(r.URL.Path)-7:]=="/wakeup": h.Wakeup(w,r); return
			case len(r.URL.Path)>=10 && r.URL.Path[len(r.URL.Path)-10:]=="/telemetry": h.Telemetry(w,r); return
			}
		}
		http.NotFound(w,r)
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request){ w.Write([]byte("ok")) })
	logger.Info("control-plane listening", "port", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, mux))
}
