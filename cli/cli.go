package cli

import "flag"

type CLIArgs struct {
	FilePath  string
	UserEmail string
}

func ParseArgs() CLIArgs {
	filePath := flag.String("file", "", "Path to audio or video file")
	userEmail := flag.String("email", "", "User email for job tracking")

	flag.Parse()

	return CLIArgs{
		FilePath:  *filePath,
		UserEmail: *userEmail,
	}
}
