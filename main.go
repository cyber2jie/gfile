package main

import (
	"github.com/spf13/cobra"
	"log"
)

func main() {
	log.SetPrefix("gfile ")
	log.SetFlags(log.Lshortfile | log.LstdFlags)
	var matcher, operate string
	var safe bool
	cmd := &cobra.Command{
		Use: "gfile <dir>",
		Run: func(cmd *cobra.Command, args []string) {
			if len(args) == 0 {
				log.Fatalf("no directory specified")
			}

			if matcher == "" {
				log.Fatalf("no match regex pattern specified")
			}

			if operate == "" {
				operate = operate_list
			}

			gf := gfileFlags{
				dir:     args[0],
				match:   matcher,
				operate: operate,
				safe:    safe,
			}

			log.Printf("use flags: %v", gf)
			run(gf)

		},
	}

	cmd.Flags().StringVarP(&matcher, "match", "m", "", "match regex pattern")
	cmd.Flags().StringVarP(&operate, "operate", "o", "", "operate type["+operates_string("|")+"]")
	cmd.Flags().BoolVarP(&safe, "safe", "s", true, "safe mode")

	if err := cmd.Execute(); err != nil {
		log.Fatalf("occur error,%v", err)
	}
}
