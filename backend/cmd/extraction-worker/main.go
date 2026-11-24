package main

import (
	"context"
	"errors"
	"fmt"
	"group-platform/internal/adapter"
	"group-platform/internal/config"
	"group-platform/internal/repository"
	"group-platform/internal/service"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "extraction worker stopped: configuration or dependency unavailable")
		os.Exit(1)
	}
}
func run() error {
	c, err := config.LoadExtractionWorker(os.Getenv)
	if err != nil {
		return err
	}
	if len(os.Args) > 2 || (len(os.Args) == 2 && os.Args[1] != "migrate") {
		return errors.New("invalid worker command")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := adapter.OpenMySQL(c.Database)
	if err != nil {
		return err
	}
	defer db.Close()
	if len(os.Args) == 2 {
		timed, cancel := context.WithTimeout(ctx, 45*time.Second)
		defer cancel()
		return adapter.MigrateN3(timed, db)
	}
	timed, cancel := context.WithTimeout(ctx, 5*time.Second)
	var schema int
	err = db.QueryRowContext(timed, `SELECT COUNT(*) FROM schema_migrations WHERE version='007_teacher_extraction'`).Scan(&schema)
	cancel()
	if err != nil || schema != 1 {
		return errors.New("worker schema unavailable")
	}
	info, err := os.Stat(c.OriginalDir)
	if err != nil || !info.IsDir() {
		return errors.New("original directory unavailable")
	}
	info, err = os.Stat(c.OCRExecutable)
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("OCR executable unavailable")
	}
	pdf, err := adapter.NewTeacherPDF()
	if err != nil {
		return err
	}
	defer pdf.Close()
	store := adapter.ExtractionStore{DB: db}
	worker := service.ExtractionWorker{Store: store, Originals: adapter.TeacherExtractionOriginalReader{Root: c.OriginalDir}, Extractor: adapter.TeacherDocuments{OCR: adapter.TesseractTeacherOCR{Executable: c.OCRExecutable, TempDir: c.OriginalDir, ScaleDivisor: 1}, PDF: pdf}}
	for ctx.Err() == nil {
		broker, e := adapter.OpenExtractionRabbit(ctx, c.BrokerURL, c.Queue)
		retryReason := "message broker connection unavailable"
		if e == nil {
			fmt.Fprintln(os.Stdout, "extraction worker connected")
			e = runSession(ctx, store, broker, worker.Handle)
			if e != nil {
				retryReason = e.Error()
			}
			broker.Close()
		}
		if e != nil && ctx.Err() == nil {
			fmt.Fprintf(os.Stderr, "extraction worker retrying: %s\n", retryReason)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(5 * time.Second):
		}
	}
	return nil
}

type extractionBroker interface {
	repository.ExtractionPublisher
	Consume(context.Context, func(context.Context, []byte) (repository.ExtractionDisposition, error)) error
	Close()
}

func runSession(ctx context.Context, store repository.ExtractionOutbox, broker extractionBroker, handle func(context.Context, []byte) (repository.ExtractionDisposition, error)) error {
	session, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- broker.Consume(session, handle) }()
	defer func() { cancel(); broker.Close(); <-done }()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-session.Done():
			return nil
		case err := <-done:
			done <- err
			if err == nil {
				return errors.New("message consumer session ended")
			}
			return err
		case <-ticker.C:
			timed, stop := context.WithTimeout(session, 10*time.Second)
			err := store.Recover(timed)
			if err == nil {
				_, err = service.RelayExtractionOne(timed, store, broker)
			}
			stop()
			if err != nil {
				return errors.New("database outbox recovery or relay failed")
			}
		}
	}
}
