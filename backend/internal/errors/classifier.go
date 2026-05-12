package errors

func IsNotFound(err error) bool {
	if err == nil {
		return false
	}

	errMsg := err.Error()
	return errMsg == "ent: Entity not found" ||
		contains(errMsg, "not found")
}

func IsDuplicateKey(err error) bool {
	if err == nil {
		return false
	}

	errMsg := err.Error()
	return contains(errMsg, "UNIQUE constraint failed") ||
		contains(errMsg, "duplicate key") ||
		contains(errMsg, "Duplicate entry")
}

func IsValidationError(err error) bool {
	if err == nil {
		return false
	}

	errMsg := err.Error()
	return contains(errMsg, "invalid") ||
		contains(errMsg, "required") ||
		contains(errMsg, "validation")
}

func IsTimeout(err error) bool {
	if err == nil {
		return false
	}

	errMsg := err.Error()
	return contains(errMsg, "timeout") ||
		contains(errMsg, "context deadline exceeded") ||
		contains(errMsg, "i/o timeout")
}

func IsDatabaseError(err error) bool {
	if err == nil {
		return false
	}

	errMsg := err.Error()
	return contains(errMsg, "sql") ||
		contains(errMsg, "database") ||
		contains(errMsg, "connection") ||
		contains(errMsg, "driver")
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && containsHelper(s, substr)
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
