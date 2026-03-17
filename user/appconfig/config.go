package appconfig

type AddConfig struct {
	Mysql struct {
		Host     string
		Port     int
		User     string
		Password string
		Database string
	}
	Redis struct {
		Host     string
		Port     int
		Password string
		Database int
	}
	SendSms struct {
		Account  string
		Password string
	}
	RealName struct {
		SecretId  string
		SecretKey string
	}
	AilPay struct {
		AppId      string
		PrivateKey string
		NotifyUrl  string
		ReturnUrl  string
	}

	QiNiuYun struct {
		AccessKey string
		SecretKey string
		Bucket    string
		Url       string
	}
}
