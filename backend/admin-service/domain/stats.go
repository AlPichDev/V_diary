package domain

type DayCount struct {
	Day   string
	Count int32
}

type NamedCount struct {
	Name  string
	Count int32
}

type TopUser struct {
	UserID       string
	Username     string
	EntriesCount int32
}

type DashboardStats struct {
	TotalUsers              int32
	NewUsersToday           int32
	NewUsersWeek            int32
	TotalEntries            int32
	EntriesToday            int32
	EntriesWeek             int32
	AvgAudioDuration        float64
	RegistrationsByDay      []DayCount
	EntriesByDay            []DayCount
	EmotionDistribution     []NamedCount
	TopKeywords             []NamedCount
	SentimentPositive       int32
	SentimentNegative       int32
	TranscriptionPending    int32
	TranscriptionProcessing int32
	TranscriptionCompleted  int32
	TranscriptionFailed     int32
	TopUsersByEntries       []TopUser
	QueueSize               int32
	SystemHealth            map[string]string
}
