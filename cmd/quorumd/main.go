package main

import (
    "encoding/json"
    "flag"
    "io"
    "log"
    "net/http"
    "os"
    "path/filepath"
    "strconv"

    "github.com/LYH2263/go-quorumledger"
)

func main() {
    addr := flag.String("addr", ":8221", "listen address")
    replica := flag.String("replica", "local", "replica id")
    cluster := flag.String("cluster", "default", "cluster id")
    half := flag.Bool("half-read", true, "allow half-commit reads")
    flag.Parse()

    eng, err := quorumledger.New(quorumledger.Options{
        ClusterID:     *cluster,
        ReplicaID:     *replica,
        AllowHalfRead: *half,
    })
    if err != nil {
        log.Fatal(err)
    }
    defer eng.Close()

    web := "web"
    if _, err := os.Stat(web); err != nil {
        web = filepath.Join("..", "..", "web")
    }

    mux := http.NewServeMux()
    mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(web))))
    mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Path != "/" {
            http.NotFound(w, r)
            return
        }
        http.ServeFile(w, r, filepath.Join(web, "index.html"))
    })
    mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
        writeJSON(w, eng.Health())
    })
    mux.HandleFunc("/api/stats", func(w http.ResponseWriter, r *http.Request) {
        writeJSON(w, eng.Stats())
    })
    mux.HandleFunc("/api/entries", func(w http.ResponseWriter, r *http.Request) {
        writeJSON(w, eng.Recent(50))
    })
    mux.HandleFunc("/api/append", func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Error(w, "method", http.StatusMethodNotAllowed)
            return
        }
        var req struct {
            Key   string `json:"key"`
            Value string `json:"value"`
        }
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
            http.Error(w, err.Error(), 400)
            return
        }
        res, err := eng.Append(r.Context(), req.Key, []byte(req.Value))
        if err != nil {
            http.Error(w, err.Error(), 500)
            return
        }
        writeJSON(w, res)
    })
    mux.HandleFunc("/api/read", func(w http.ResponseWriter, r *http.Request) {
        key := r.URL.Query().Get("key")
        level := quorumledger.ReadConsistency(r.URL.Query().Get("level"))
        if level == "" {
            level = quorumledger.ReadCommitted
        }
        res, err := eng.Read(r.Context(), key, level)
        if err != nil {
            http.Error(w, err.Error(), 500)
            return
        }
        writeJSON(w, res)
    })
    mux.HandleFunc("/api/replicas", func(w http.ResponseWriter, r *http.Request) {
        switch r.Method {
        case http.MethodGet:
            writeJSON(w, eng.ListReplicas())
        case http.MethodPost:
            var info quorumledger.ReplicaInfo
            b, _ := io.ReadAll(r.Body)
            if err := json.Unmarshal(b, &info); err != nil {
                http.Error(w, err.Error(), 400)
                return
            }
            if err := eng.RegisterReplica(info); err != nil {
                http.Error(w, err.Error(), 400)
                return
            }
            writeJSON(w, map[string]any{"ok": true})
        default:
            http.Error(w, "method", http.StatusMethodNotAllowed)
        }
    })
    mux.HandleFunc("/api/pending", func(w http.ResponseWriter, r *http.Request) {
        writeJSON(w, eng.PendingSummary())
    })
    mux.HandleFunc("/api/sync/", func(w http.ResponseWriter, r *http.Request) {
        peer := r.URL.Path[len("/api/sync/"):]
        fromStr := r.URL.Query().Get("from")
        from, _ := strconv.ParseUint(fromStr, 10, 64)
        if from == 0 {
            from, _, _ = eng.PlanSync(peer)
        }
        writeJSON(w, eng.ExportFrom(from, 128))
    })

    log.Printf("法定人数记账 replica=%s on %s", *replica, *addr)
    log.Fatal(http.ListenAndServe(*addr, mux))
}

func writeJSON(w http.ResponseWriter, v any) {
    w.Header().Set("Content-Type", "application/json")
    _ = json.NewEncoder(w).Encode(v)
}
