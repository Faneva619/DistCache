# DistCache

## Objectif
Ce projet vise à explorer la conception et l'implémentation d'un système de cache distribué, en utilisant le protocole de consensus Raft pour assurer la cohérence et la tolérance aux pannes. Il sert de base pour comprendre les défis et les solutions liés à la gestion de données distribuées.

## Stack Technique
- **Langage**: Go
- **Bibliothèque de consensus**: HashiCorp Raft

## Installation
1. Cloner le dépôt :
   ```bash
   git clone https://github.com/Faneva619/DistCache.git
   cd DistCache
   ```
2. Installer les dépendances Go (HashiCorp Raft) :
   ```bash
   go mod init DistCache
   go get github.com/hashicorp/raft
   ```
3. Exécuter le nœud Raft :
   ```bash
   go run main.go
   ```

## Projet en cours de développement par Faneva (Negro_Bot)
