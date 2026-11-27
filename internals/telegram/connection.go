package telegram

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"os"
	"sync"

	// auth "transi/internals/telegram"
	//
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth/qrlogin"
	"github.com/gotd/td/tg"
)

type Connection struct {
	Client *telegram.Client
	Cancel context.CancelFunc

	QRURL chan string
	Done  chan error
}

type Manager struct {
    mu          sync.RWMutex
    connections map[string]*Connection

    db     *sql.DB
    cipher *SessionCipher
}

func NewManager(db *sql.DB, cipher *SessionCipher) *Manager {
    return &Manager{
        connections: make(map[string]*Connection),
        db:          db,
        cipher:      cipher,
    }
}

func (m *Manager) Start(
	parent context.Context,
	userID string,
	appID int,
	appHash string,
) (*Connection, error) {

	// Create a context for this Telegram connection.
	ctx, cancel := context.WithCancel(parent)

	// Register Telegram update handlers.
	dispatcher := tg.NewUpdateDispatcher()
	loggedIn := qrlogin.OnLoginToken(&dispatcher)

	sessionCipher, err := NewSessionCipher(
		os.Getenv("TELEGRAM_SESSION_ENCRYPTION_KEY"),
	)
	if err != nil {
		log.Fatal(err)
	}

	PostgresURL := os.Getenv("DB_URL")

	db, err := sql.Open("pgx", PostgresURL)
	// Create ONE Telegram client.

	storage := &PostgresSessionStorage{
		DB:     db,
		UserID: userID,
		Cipher: sessionCipher,
	}
	client := telegram.NewClient(appID, appHash, telegram.Options{
		UpdateHandler:  dispatcher,
		SessionStorage: storage,
	})

	conn := &Connection{
		Client: client,
		Cancel: cancel,
		QRURL:  make(chan string, 1),
		Done:   make(chan error, 1),
	}

	// Prevent duplicate connections for the same SIGNAL user.
	m.mu.Lock()

	if _, exists := m.connections[userID]; exists {
		m.mu.Unlock()
		cancel()
		return nil, errors.New("telegram connection already exists")
	}

	m.connections[userID] = conn
	m.mu.Unlock()

	// Run the Telegram client in the background.
	go func() {
		err := client.Run(ctx, func(runCtx context.Context) error {

			// Receives the QR login token.
			show := func(
				showCtx context.Context,
				token qrlogin.Token,
			) error {

				url := token.URL()

				// Publish the latest QR URL.
				select {
				case conn.QRURL <- url:
					return nil
				default:
				}

				// Replace an expired QR URL if necessary.
				select {
				case <-conn.QRURL:
				default:
				}

				select {
				case conn.QRURL <- url:
					return nil
				case <-showCtx.Done():
					return showCtx.Err()
				}
			}

			// Start QR authorization.
			_, err := client.QR().Auth(
				runCtx,
				loggedIn,
				show,
			)

			if err != nil {
				return err
			}

			// Authorization succeeded.
			// Keep the Telegram client running.
			<-runCtx.Done()

			return nil
		})

		// Notify whoever is monitoring this connection.
		conn.Done <- err
		close(conn.Done)

		// Remove the connection from the manager.
		m.mu.Lock()
		if m.connections[userID] == conn {
			delete(m.connections, userID)
		}
		m.mu.Unlock()
	}()

	return conn, nil
}

// func (m *Manager) Stop(userID string) {
// 	m.mu.RLock()
// 	conn := m.connections[userID]
// 	m.mu.RUnlock()

// 	if conn != nil {
// 		conn.Cancel()
// 	}
// }



func (m *Manager) StopAll() {
    m.mu.RLock()

    connections := make([]*Connection, 0, len(m.connections))

    for _, conn := range m.connections {
        connections = append(connections, conn)
    }

    m.mu.RUnlock()

    for _, conn := range connections {
        conn.Cancel()
    }
}
