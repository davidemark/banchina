go mod init banchina
go get modernc.org/sqlite
go get golang.org/x/crypto/bcrypt
go get github.com/joho/godotenv

non viene selezionato in automatico lo user loggato nel campo ormeggiatore della modale.
questo rompe tutto il resto

nelle statistiche oltre a ormeggi e disormeggi voglio aggiungere la colonna delle corse annullate