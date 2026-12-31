# CI/CD Pipeline Aplikasi Golang

Pipeline: **Aplikasi Go → Docker Image → Docker Hub**, diotomatisasi dengan GitHub Actions.

## Alur
1. Push atau pull request ke branch `main`.
2. Job `test`: `go vet`, `go test`, `go build`.
3. Job `docker` (hanya saat push dan test sukses): build image, lalu push ke Docker Hub dengan tag `latest` dan SHA commit.

## Secrets yang dibutuhkan
- `DOCKERHUB_USERNAME`
- `DOCKERHUB_TOKEN`

## Menjalankan image
    docker run -p 8080:8080 <username>/go-cicd-quiz:latest

Buka http://localhost:8080

## Referensi
https://www.youtube.com/watch?v=YjpoNvYt8Iw
