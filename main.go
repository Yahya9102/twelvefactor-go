package main

func main() {

	/*

		cfg := config.Load()
		mux := http.NewServeMux()

		mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, "OK")
		})

		server := &http.Server {
			Addr: ":" + cfg.Port,
			Handler: mux,
		}
		go func() {
			log.Println("starting server on port", cfg.Port)
			if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatal(err)
			}
		}()
		stop := make(chan os.Signal, 1)
		signal.Notify(stop, syscall.SIGABRT, syscall.SIGALRM)

		<- stop

		log.Println("shutdown signal recieved")


		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			log.Fatal("Graceful shutdown failed", err)
		}

		log.Println("server stopped gracefully")
	*/
}