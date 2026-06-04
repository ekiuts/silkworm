package main

import (
	"flag"
	"fmt"
	"os"
)

// Launch the program and execute as directed by the supplied flag
func main() {
	helpshort := flag.Bool("h", false, "Display help information")
	helplong := flag.Bool("help", false, "Display help information")
	createshort := flag.Bool("c", false, "Run main program")
	createlong := flag.Bool("create", false, "Run main program")
	versionshort := flag.Bool("v", false, "Display Program Version")
	versionlong := flag.Bool("version", false, "Display Program Version")
	flag.Parse()

	if flag.NFlag() > 0 {
		switch {
		case *helpshort, *helplong:
			help()
		case *createshort, *createlong:
			logo()
			credits()
			clearout(temp)
			serialize()
			sifter()
		case *versionshort, *versionlong:
			Cyan.Println(bv)
		}
	} else {
		alert("No arguments found - ")
	}
}

// Provide and highlight an informational message
func inform(message string) {
	Yellow.Printf("%s", "** ")
	fmt.Print(message)
	Yellow.Println(" **")
}

// Print a colourized error message
func alert(message string) {
	Red.Printf("\n%s", "Error: ")
	fmt.Printf("%s", message)
	BGRed.Println(halt)
	inform("Use -h to display help information")
	os.Exit(0)
}

// Print help information for using the program
func help() {
	Yellow.Println("\nUsage:")
	fmt.Println("  [program] [flag]")
	Yellow.Println("\n Flags:")
	Green.Printf("%s", "  -h, -help")
	fmt.Println("		Help Information")
	Green.Printf("%s", "  -c, -create")
	fmt.Println("	   	Run main program")
	Green.Printf("%s", "  -v, -version")
	fmt.Println("		Display Program Version")
	Yellow.Println("\nExample:")
	fmt.Println("  From the folder containing your compiled executable, run:")
	Green.Printf("%s", "    silkworm")
	Yellow.Println("\nHelp:")
	fmt.Println("  For more information go to:")
	Green.Println("    https://github.com/farghul/silkworm.git")
}

func logo() {
	Cyan.Println(" ▗▄▄▖▗▄▄▄▖▗▖   ▗▖ ▗▖▗▖ ▗▖ ▗▄▖ ▗▄▄▖ ▗▖  ▗▖")
	Cyan.Println("▐▌     █  ▐▌   ▐▌▗▞▘▐▌ ▐▌▐▌ ▐▌▐▌ ▐▌▐▛▚▞▜▌")
	Cyan.Println(" ▝▀▚▖  █  ▐▌   ▐▛▚▖ ▐▌ ▐▌▐▌ ▐▌▐▛▀▚▖▐▌  ▐▌")
	Cyan.Println("▗▄▄▞▘▗▄█▄▖▐▙▄▄▖▐▌ ▐▌▐▙█▟▌▝▚▄▞▘▐▌ ▐▌▐▌  ▐▌")
	Cyan.Println(bv)
}

func credits() {
	fmt.Println("\nA ticket creation tool for Jira")
	fmt.Println("Created by Byron Stuike")
}
