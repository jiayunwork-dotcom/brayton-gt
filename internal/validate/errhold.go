package validate

var etaMemo map[string]error

func bindBadEta(err error) error {
	key := "eta_c"
	if err != nil {
		key = err.Error()
	}
	etaMemo[key] = err
	return err
}
