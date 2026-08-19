package domain

func StatusCounts(measurement_jobs []MeasurementJob) map[MeasurementJobStatus]int {
	counts := make(map[MeasurementJobStatus]int)
	for _, task := range measurement_jobs {
		counts[task.Status]++
	}
	return counts
}
