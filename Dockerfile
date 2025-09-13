# Go rasmiy asosli konteynerni olish
FROM golang:1.21-alpine as builder

# Ishlaydigan papkaga kiring
WORKDIR /app

# Go mod va go sum fayllarini nusxalash
COPY go.mod go.sum ./

# Go modlarni yuklash
RUN go mod tidy

# Dastur kodini nusxalash
COPY . .

# Dastur yaratish
RUN go build -o main .

# Minimalist konteynerni yaratish
FROM alpine:latest

# Kerakli paketlarni o'rnatish
RUN apk --no-cache add ca-certificates

# Yaratilgan dasturni yangi konteynerga nusxalash
WORKDIR /root/

COPY --from=builder /app/main .

# Ma'lumotlar va rasmlar kataloglarini konteynerda sozlash
VOLUME /root/data
VOLUME /root/uploads/images

# Serverni ishga tushurish
CMD ["./main"]
