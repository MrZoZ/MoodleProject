# Course API – Route Tests

Base URL: `http://localhost:4000`

Use in Bruno / Postman. For POST and PUT: Body → JSON.
Replace `{id}` with the `id` returned by the create request.

---

## GET all courses
```
GET http://localhost:4000/course
```

## GET one course
```
GET http://localhost:4000/course/{id}
```

## POST create course
```
POST http://localhost:4000/course
```
Body (JSON):
```json
{
  "coursename": "Go Basics",
  "price": 49,
  "author": {
    "fullname": "Ada Lovelace",
    "website": "https://example.com"
  }
}
```

## PUT update course
```
PUT http://localhost:4000/course/{id}
```
Body (JSON):
```json
{
  "coursename": "Go Basics Updated",
  "price": 59,
  "author": {
    "fullname": "Grace Hopper",
    "website": "https://example.org"
  }
}
```

## DELETE one course
```
DELETE http://localhost:4000/course/{id}
```

## DELETE all courses
```
DELETE http://localhost:4000/course
```
> Warning: deletes every course.

## GET save courses to file
```
GET http://localhost:4000/save
```

## GET home
```
GET http://localhost:4000/
```
