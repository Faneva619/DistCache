
package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/hashicorp/raft"
)

// FSM est une implémentation simple de Finite State Machine pour Raft.
type FSM struct{}

// Apply applique une commande à la FSM.
func (f *FSM) Apply(log *raft.Log) interface{} {
	// Ici, vous traiteriez la commande et mettriez à jour l'état de votre cache.
	// Pour cette démo, nous ne faisons rien de complexe.
	return nil
}

// Snapshot retourne un instantané de l'état de la FSM.
func (f *FSM) Snapshot() (raft.FSMSnapshot, error) {
	return &FSMSnapshot{}, nil
}

// Restore restaure l'état de la FSM à partir d'un instantané.
func (f *FSM) Restore(rc io.ReadCloser) error {
	return fmt.Errorf("not implemented")
}

// FSMSnapshot est une implémentation simple de FSMSnapshot.
type FSMSnapshot struct{}

// Persist écrit l'état de l'instantané dans un lavabo.
func (f *FSMSnapshot) Persist(sink raft.SnapshotSink) error {
	sink.Close()
	return nil
}

// Release est appelé lorsque l'instantané n'est plus nécessaire.
func (f *FSMSnapshot) Release() {}

func main() {
	// Configuration Raft par défaut
	config := raft.DefaultConfig()
	config.LocalID = raft.ServerID("node1") // ID unique pour ce nœud

	// Créer un répertoire pour le stockage des données Raft
	raftDir := "./raft_data"
	if err := os.MkdirAll(raftDir, 0755); err != nil {
		log.Fatalf("Failed to create raft data directory: %v", err)
	}

	// Créer un magasin de transport en mémoire (pour la démo)
	// Dans un système réel, vous utiliseriez un transport réseau.
	transport, err := raft.NewInmemTransport(":12345")
	if err != nil {
		log.Fatalf("Failed to create in-memory transport: %v", err)
	}

	// Créer un magasin de journaux en mémoire (pour la démo)
	logStore := raft.NewInmemStore()

	// Créer un magasin stable en mémoire (pour la démo)
	stableStore := raft.NewInmemStore()

	// Créer un magasin d'instantanés sur disque
	snapshotStore, err := raft.NewFileSnapshotStore(raftDir, 1, os.Stderr)
	if err != nil {
		log.Fatalf("Failed to create file snapshot store: %v", err)
	}

	// Créer une FSM
	fsm := &FSM{}

	// Initialiser le nœud Raft
	rf, err := raft.NewRaft(config, fsm, logStore, stableStore, snapshotStore, transport)
	if err != nil {
		log.Fatalf("Failed to create Raft node: %v", err)
	}

	// Démarrer le cluster Raft (pour un seul nœud, il devient le leader)
	configuration := raft.Configuration{
		Servers: []raft.Server{
			{
				ID:      config.LocalID,
				Address: transport.LocalAddr(),
			},
		},
	}
	rf.BootstrapCluster(configuration)

	fmt.Println("Nœud Raft initialisé. En attente de devenir leader...")

	// Garder le programme en cours d'exécution
	select { // Bloque indéfiniment
	case <-time.After(30 * time.Second):
		fmt.Println("Exemple terminé après 30 secondes.")
	}
}
