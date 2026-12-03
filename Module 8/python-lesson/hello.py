student = input("Student name: ")
try:
    testPoints = int(input("Total Points Possible: "))
    score1 = float(input("Test Score: "))
    bonus = float(input("Bonus Points: "))
    if testPoints <= 0 or score1 < 0 or bonus < 0:
        print("Enter positive numbers only.")
    else:
        total_score = score1 + bonus
        percentage = (total_score / testPoints) * 100
        print(f"{student}: {percentage:.2f}%")
        if percentage >= 90:
            print("Grade: A")
        elif percentage >= 80:
            print("Grade: B")
        elif percentage >= 70:
            print("Grade: C")
        elif percentage >= 60:
            print("Grade: D")
        else:
            print("Grade: F")
except ValueError:
    print("Please enter valid numbers.")

student_grades = [88, 92, 79, 85]
def calculate_average(grades):
    return sum(grades) / len(grades) if grades else 0
for student, percentage in enumerate(student_grades, start=1):
    print(f"Student {student}: {percentage}%")
print(f"Average: {calculate_average(student_grades):.2f}%")