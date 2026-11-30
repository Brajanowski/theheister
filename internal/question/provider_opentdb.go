package question

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"errors"
	"math/rand"
	"net/http"
)

type OpentdbProvider struct {}

type opentdbResponseResult struct {
	Question 			string   `json:"question"`
	CorrectAnswer 		string 	 `json:"correct_answer"`
	IncorrectAnswers 	[]string `json:"incorrect_answers"`
}

type opentdbResponse struct {
	ResponseCode 	int 					`json:"response_code"`
	Results 		[]opentdbResponseResult `json:"results"`
}

func (opentdb *OpentdbProvider) Random() (Question, error) {
	url := "https://opentdb.com/api.php?amount=1&difficulty=hard&type=multiple"
	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("Failed to get a question, err: %s\n", err)
		return Question{}, err
	}
	defer resp.Body.Close()

	htmlData, err := io.ReadAll(resp.Body) 
	if err != nil {
		fmt.Printf("Failed to read response body: %s\n", err)
		return Question{}, err
	}

	//fmt.Println(string(htmlData))

	var response opentdbResponse
	err = json.Unmarshal(htmlData, &response)
	if err != nil {
		fmt.Printf("Failed to unmarshal json: %s\n", err)
		return Question{}, err
	}

	if response.ResponseCode != 0 {
		fmt.Printf("Received non zero response code from opentdb, code: %d\n", response.ResponseCode)
		return Question{}, errors.New("Non zero response code")
	}

	if len(response.Results) < 1 {
		fmt.Print("Got zero results in response from opentdb!\n")
		fmt.Printf("count: %d\n", len(response.Results))
		return Question{}, errors.New("Zero results")
	}

	// @TODO: a lot of copies is done here and unnecessary passes, please revisit and optimize this code later

	result := &response.Results[0]
	question := Question{
		Question: html.UnescapeString(result.Question),
		Answers: append(result.IncorrectAnswers, result.CorrectAnswer),
		CorrectAnswerIndex: -1,
	}

	rand.Shuffle(len(question.Answers), func(i, j int) {
		question.Answers[i], question.Answers[j] = question.Answers[j], question.Answers[i]
	})

	for i := range(question.Answers) {
		if question.Answers[i] == result.CorrectAnswer {
			question.CorrectAnswerIndex = i
			break
		}
	}

	for i := range(question.Answers) {
		question.Answers[i] = html.UnescapeString(question.Answers[i])
	}

	return question, nil
}

