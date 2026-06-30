package bootstrap

func Boot() {

	InitLogger()

	InitAuth()

	InitValidator()

	InitDatabase()

	InitRedis()

	InitScheduler()

	InitHTTP()
}
