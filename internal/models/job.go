package models

type EmailJob struct {
	ID      int
	To      string
	Subject string
	Message string
}
