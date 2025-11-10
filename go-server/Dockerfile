# Menggunakan golagn versi 1.24 jadi docker akan
# Mengambl image golang versi 1.24
FROM golang:1.24

# Mengatur direktory utama untuk kerja dengan docker
WORKDIR /app

# Menyalin File dan dipindahkan ke dalam direktoy utama (/app)
COPY go.mod ./
COPY go.sum ./

# Mengunduh semua dependensi yagn terdftar.
RUN go mod download

# Menyalin semua file dari direktory saat ini ke dalam direktory utama di dalam container
COPY . .

# membangun 
RUN go build -o main .

CMD ["./main"]
