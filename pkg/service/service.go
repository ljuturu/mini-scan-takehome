package service

import (
	"context"
	"encoding/json"
	"encoding/base64"
	"fmt"
	"sync"
	"time"

	"cloud.google.com/go/pubsub"
	"github.com/censys/scan-takehome/pkg/scanning"
)

// ToDo: Make an init for pubsub client and DB conn instead of passing the db object to every func

func ConsumePubsub(db DBConn) {
	projectId := "test-project"
	subId := "scan-sub"
	ctx := context.Background()

	client, err := pubsub.NewClient(ctx, projectId)
	if err != nil {
		panic(err)
	}
	defer client.Close()

	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		defer wg.Done()
		if err := recvMsgs(ctx, client, subId, db); err != nil {
			fmt.Printf("recvMsgs failed: %v", err)
		}
	}()

	time.Sleep(5 * time.Second)
}


func recvMsgs(ctx context.Context, client *pubsub.Client, subId string, db DBConn) error {
	var scan scanning.Scan
	sub := client.Subscription(subId)
	err := sub.Receive(ctx, func(ctx context.Context, msg *pubsub.Message) {
		fmt.Printf("Received the message: %s\n", string(msg.Data))
		
		err := json.Unmarshal(msg.Data, &scan)
		if err != nil {
			fmt.Errorf("Couldn't Unmarshall the Json: %w", err)
		}
		err = procMsg(scan, db)
		if err != nil {
			fmt.Println("Message processing failed: %w", err)
		}

		msg.Ack()
	})

	if err != nil {
		return fmt.Errorf("Subscription received error: %w", err)
	}

	return nil
}


func procMsg(scan scanning.Scan, db DBConn) error {
	// Query for existing Ip/Port/Service record
	id, ts, err := db.QueryScan(scan.Ip, scan.Port, scan.Service)
	if err != nil {
		fmt.Errorf("Couldn't find the scan record in DB: %w", err)
		return err
	}
	if ts == 0 || scan.Timestamp > ts {
		resStr, err := GetRespStr(scan)
		if err != nil {
			fmt.Println("Couldn't get the response string")
			return err
		}
		if resStr != "" {
			// if no existing ts found 
			if id == 0 || ts == 0 {
				id, err := db.InsertScan(scan.Ip, scan.Port, scan.Service, scan.Timestamp, scan.DataVersion, resStr)
				if err != nil {
					fmt.Errorf("Couldn't insert the scan record into DB: %w", err)
					return err
				}
				fmt.Println("inserted the record with id:", id)
			}
			// if the msg Timestamp is later than the one found in the DB
			if scan.Timestamp > ts {
				// UpdateScan - id, ts, data_version, data - check data version and convert data only then
				cnt, err := db.UpdateScan(id, scan.Timestamp, scan.DataVersion, resStr)
				if err != nil {
					fmt.Errorf("Couldn't update the scan record into DB: %w", err)
					return err
				}
				fmt.Println("number of records updated:", cnt)
				
			}
		}
	}
	return nil
}


// Sanitize/Normalize the response string
func GetRespStr(scan scanning.Scan) (string, error) {
	var resStr string
	if scan.DataVersion == 1 {
		if data, ok := scan.Data.(map[string]interface{}); ok {
			encInterface := data["response_bytes_utf8"]
			if encStr, ok := encInterface.(string); ok {
			
				decBytes, err := base64.StdEncoding.DecodeString(encStr)
				if err != nil {
					fmt.Println("Error decoding Base64:", err)
					return "", err
				}

				resStr = string(decBytes)
			}
		} 
	} else {
		if data, ok := scan.Data.(map[string]interface{}); ok {
			resInterface := data["response_str"]
			if testStr, ok := resInterface.(string); ok {
				resStr = testStr
			}
		}
	}
	return resStr, nil
}