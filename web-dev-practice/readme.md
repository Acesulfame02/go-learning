# This is Practice of Backend Systems Using Go Lang.

## DAY 1
- I have learnt go get <pacakge name> is how packages are added to go project.
- will see how simple web app is created then after will have more knowledge about go web applications
- binders, middle-ware, and payload and response types allowing for an in-depth understanding of software development.
- So learning from Free Code Camp first.
- a package is a set of files that reside in the same folder and can be called into another pacakage as a module
- added air to a project which is an equivalent of nodemon for faster development loading 
- added fiber to project as express.js equivalent.
- air uses .toml file and has a good enough setup during development.

## Day 2 

- Learnt Curl for post is: 

```curl
curl -X POST http://localhost:4000/api/todos \
  -H "Content-Type: application/json" \
  -d '{"body":"Hello World"}'
```

- that us the standard curl, mordern curl would be:

```curl 
curl --json '{"body":"Hello WOrld"}' https://localhost:4000/api/todos
```

- this is of course testing apis using the terminal.
- also learnt how to add an api to go server.
- will continue learning.
- update made in stuff.
- curls put or patch method being:

```curl 
curl -X PATCH "http://localhost:4000/api/todos/1" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Jane Doe",
    "email": "jane.new@example.com",
    "role": "admin"
  }'
```

- learning a lot about curl as I research and stick to using the terminal.
- should understand what patch does though.
- Curl to delete

```curl
curl -X DELETE https://localhost:4000/api/todos/1
```

- done correctly
