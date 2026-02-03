package main

import (
	"encoding/json"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

// Define a struct to hold the plug IP addresses
type plugConfigs struct {
	Webserver   string `json:"webserver"`
	PlugConfigs []string `json:"plugs"`
}

// Define a struct to hold the plugs and their status
type Plug struct {
	IP           string
	Name         string
	FriendlyName string
	Status       int
}

// Define an array to hold all the plugs
//var plugs []Plug

func togglePlug(ip_address string, w http.ResponseWriter) {
	// Toggle the switch
	resp, err := http.Get(`http://` + ip_address + `/cm?cmnd=Power%20Toggle`)
	if err != nil {
		log.Println("Failed to fetch data: %v", err)
		fallbackResponse(w)
		return
	}
	defer resp.Body.Close()
}

type Response struct {
	Message string `json:"message"`
}

func fallbackResponse(w http.ResponseWriter) {
	//response := Response{Message: "Fallback message"}
	w.WriteHeader(http.StatusOK)
	//json.NewEncoder(w).Encode(response)
}

func getPlugStatus(ip_address string, w http.ResponseWriter) Plug {
	var friendlyname (string)
	var plug (Plug)


	// Fetch JSON data from API
	http.DefaultClient.Timeout = 2 * time.Second
	resp, err := http.Get(`http://` + ip_address + `/cm?cmnd=Status`)
	if err != nil {
		log.Println("Failed to fetch data: %v", err)
		fallbackResponse(w)
		return (plug)
	}
	defer resp.Body.Close()

	// Read the response bodyopenshift startup bad certificate
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("Failed to read response body: %v", err)
		fallbackResponse(w)
		return (plug)
	}

	// Parse JSON data into a map
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		log.Println("Failed to parse JSON: %v", err)
		fallbackResponse(w)
		return (plug)
	}
	//log.Println(result)
	//if !ok || result == nil {
	//	log.Println("Response missing or nil")
	//	fallbackResponse(w)
	//	return plug
	//}

	// Extract and print required fields
	statusVal, ok := result["Status"]
	if !ok || statusVal == nil {
		log.Println("Status field missing or nil in response")
		fallbackResponse(w)
		return plug
	}
	status, ok := statusVal.(map[string]interface{})
	if !ok {
		log.Println("Status field is not a map")
		fallbackResponse(w)
		return plug
	}

	id := status["DeviceName"].(string)
	name := status["FriendlyName"].([]interface{})
	power := status["Power"]

	// Print extracted fields
	//fmt.Printf("ID: %s\n", id)
	//fmt.Printf("Name: %s\n", name)
	// Flatten the interface, there should only be 1 value in this case
	for _, value := range name {
		friendlyname = value.(string)
	}
	//fmt.Printf("Power: %d\n", int(power.(float64))) // Convert float64 to int

	// power could be a string or a number
	//switch v := power.(type) {
	switch power.(type) {
	case float64:
		//fmt.Printf("ID: %s, Value (number): %f\n", power, v)
		plug = Plug{IP: ip_address, Name: id, FriendlyName: friendlyname, Status: int(power.(float64))}
	case string:
		//fmt.Printf("ID: %s, Value (string): %s\n", power, v)
		if power == "0" {
			plug = Plug{IP: ip_address, Name: id, FriendlyName: friendlyname, Status: 0}
		} else {
			plug = Plug{IP: ip_address, Name: id, FriendlyName: friendlyname, Status: 1}
		}
	}
	return plug
}

func main() {
	// Get the path to the config file from the command line
	var configFilePath string
	if len(os.Args) < 2 {
		configFilePath = "plugs.json"
	} else {
    	configFilePath = os.Args[1]
    }
	log.Println("Config file name: " + configFilePath)

	// Open the config file and get the IP/DNS list
	// plugs.json
	// {"plugs": ["ip-address","ip-address"]}
	file, err := os.Open(configFilePath)
	if err != nil {
		log.Println("Error opening config file", err.Error())
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	plugConfigs := plugConfigs{}
	err = decoder.Decode(&plugConfigs)
	if err != nil {
		log.Println("Error parsing config file", err.Error())
	}
	log.Println(plugConfigs) 
	log.Println("webserver address:", plugConfigs.Webserver)
	log.Println("Main: Iterating plug IPs:")
	for i, ip := range plugConfigs.PlugConfigs {
		log.Println(i, ip)
	}

	// Parse the HTML template
	tmpl := template.Must(template.New("index").Parse(`
    <!DOCTYPE html>
    <html>
    <head>
		<meta name="viewport" content="width=device-width, initial-scale=1">
        <style>
          body {
            background-color: #434343;
          }
          h1 {
            font-family: Arial
          }   
          div {
            border-width:2px;
            border-style:solid;
            border-color:black;
            border-radius: 10px;
            width:230px;
            padding:10px;
            font-family: Arial
          }
          a:link, a:visited {
            background-color: darkgrey;
            color: white;
            padding: 14px 25px;
            text-align: center;
            text-decoration: none;
            display: inline-block;
            border-radius: 10px;
            width: 100px;
          }
          a:hover, a:active {
            background-color: black;
          }
          .button {
            border: none;
            color: white;
            padding: 20px;
          /*  text-align: center;*/
            text-decoration: none;
            display: inline-block;
            font-size: 16px;
            margin: 4px 2px;
            cursor: pointer;
            border-radius: 50%;
          }
          .on {background-color: #0ac93d;}
          .off {background-color: #4d6653;}			
		</style>
    </head>
    <body>
   		{{range .}}
        	<div>
			    <form name={{.Name}} action="/" method="post">
				<input type="Hidden" name="IP" value="{{.IP}}">
    			<a href="http://{{.IP}}">{{.FriendlyName}}</a> <input type="submit" class="{{if eq .Status 0}}button off{{else}}button on{{end}}" value="{{if eq .Status 0}}Off{{else}}On{{end}}">
				</form>
        	</div>
	    {{else}}
	    <div>No plugs responding</div>
    	{{end}}
    </body>
    </html>
    `))

	// Set up the HTTP handler
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		var plugs []Plug

		// Handle a form post to toggle a plug
		if r.Method == http.MethodPost {
			// Parse form data
			if err := r.ParseForm(); err != nil {
				http.Error(w, "Unable to parse form", http.StatusBadRequest)
				return
			}
			togglePlug(r.FormValue("IP"), w)
			http.Redirect(w, r, "http://" + plugConfigs.Webserver + ":8080", http.StatusSeeOther)
		}

		// Fetch data from each plug
		for _, ip := range plugConfigs.PlugConfigs {
			plug := getPlugStatus(ip, w)
			if plug.Name != "" {
				plugs = append(plugs, plug)
			}
		}
		log.Println("Results:", plugs)

		// Display the plug status results
		tmpl.Execute(w, plugs)
	})

	// Start the server
	log.Println("Listening on port 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
