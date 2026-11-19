using StudentCourseApi.Models;

var builder = WebApplication.CreateBuilder(args);
var app = builder.Build();
app.UseDefaultFiles();
app.UseStaticFiles();

var courses = new List<Course>
{
    new Course {Id = 1, Code = "CMPS 360", Title = "Survey of Programming Languages", Credits = 3, Instructor = "Jeffrey Seaman"},
    new Course (Id = 2, Code = "CMPS 480", Title = "Senior Project", Credits = 3, Instructor = "Mark Voortman"),
    new Course (Id = 3, Code = "CMPS 460", Title = "Mobile Application Development", Credits = 3, Instructor = "Jeffrey Seaman"),
    new Course (Id = 4, Code = "HON 499", Title = "Honors Capstone", Credits = 3, Instructor = "Jessica McCort"),
    new Course (Id = 5, Code = "CMPS 355", Title = "Internship in Computer Science", Credits = 3, Instructor = "Mark Voortman"),
};

app.MapGet("/api/courses", () => Results.Ok(courses));

app.MapGet("/api/courses/{id:int}", (int id) =>
{
    var course = courses.FirstOrDefault(c => c.Id == id);
    return course is null ? Results.NotFound() : Results.Ok(course);
});

app.MapPost("/api/courses", (Course course) =>
{
    if (string.IsNullOrWhiteSpace(course.Code) ||
        string.IsNullOrWhiteSpace(course.Title) ||
        course.Credits < 0 || course.Credits > 6 ||
        string.IsNullOrWhiteSpace(course.Instructor))
    {
        return Results.BadRequest("Code, Title, Credits, and Instructor cannot be blank and Credits must be nonnegative.");
    }

    team.Id = courses.Count == 0 ? 1 : courses.Max(c => c.Id) + 1;
    courses.Add(course);
    return Results.Created($"/api/courses/{course.id}", course);
});

app.MapPut("/api/courses/{id:int}", (int id, Course updated) =>
{
    var course = courses.FirstOrDefault(c => c.Id == id);
    if (course is null)
    {
        return Results.NotFound($"Course with ID {id} not found");
    }

    if (string.IsNullOrWhiteSpace(updated.Code) ||
        string.IsNullOrWhiteSpace(updated.Title) ||
        updated.Credits < 0 || updated.Credits > 6 ||
        string.IsNullOrWhiteSpace(updated.Instructor))
    {
        return Results.BadRequest("Code, Title, Credits, and Instructor cannot be blank and Credits must be nonnegative.");
    }

    courses.Code = updated.Code;
    courses.Title = updated.Title;
    courses.Credits = updated.Credits;
    courses.Instructor = updated.Instructor;
    return Results.Ok(course);
});

app.MapDelete("/api/courses/{id:int}", (int id) =>
{
    var course = courses.FirstOrDefault(c => c.Id == id);
    if (course is null)
    {
        return Results.NotFound($"Course with ID {id} not found");
    }

    courses.Remove(course);
    return Results.NoContent($"Course with ID {id} has been deleted.");
});

app.Run();