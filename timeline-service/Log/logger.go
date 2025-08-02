package logger

import (
    "go.uber.org/zap"
)

var Log *zap.Logger

func InitLogger() {
    var err error

    // Gunakan development config biar ada warna di console
    Log, err = zap.NewDevelopment()
    if err != nil {
        panic("Failed to initialize logger: " + err.Error())
    }

    // Kalau mau production logging JSON (untuk monitoring tools):
    // Log, err = zap.NewProduction()
    // if err != nil {
    //     panic("Failed to initialize logger: " + err.Error())
    // }

    defer Log.Sync() // flush buffer ke disk kalau ada
}

func Info(msg string, fields ...zap.Field) {
    Log.Info(msg, fields...)
}

func Warn(msg string, fields ...zap.Field) {
    Log.Warn(msg, fields...)
}

func Error(msg string, fields ...zap.Field) {
    Log.Error(msg, fields...)
}

func Fatal(msg string, fields ...zap.Field) {
    Log.Fatal(msg, fields...)
}
