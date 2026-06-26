@echo off
go build -buildvcs=false -gcflags "all=-N -l" -o ./tmp/live-reload.exe ./sanbox/live-reload
