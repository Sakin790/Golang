from typing import TypedDict
from langgraph.graph import StateGraph, START, END


class StudentState(TypedDict):
    name: str
    marks: int
    result: str


def evaluate_marks(state: StudentState) -> dict:
    if state["marks"] >= 40:
        return {"result": "Pass"}
    return {"result": "Fail"}


# ১. Condition / Routing ফাংশন: পরের কোন শাখায় যাবে তা ঠিক করে
def route_by_marks(state: StudentState) -> str:
    if state["marks"] >= 40:
        return "pass_branch"
    return "fail_branch"


def pass_message(state: StudentState) -> dict:
    msg = f"Congrats {state['name']}! You passed with {state['marks']} marks."
    return {"result": msg}


def fail_message(state: StudentState) -> dict:
    msg = f"Keep trying {state['name']}. You scored {state['marks']} (Fail)."
    return {"result": msg}


builder = StateGraph(StudentState)

# নোডগুলো যুক্ত করা
builder.add_node("evaluate", evaluate_marks)
builder.add_node("pass_msg", pass_message)
builder.add_node("fail_msg", fail_message)

# শুরু থেকে evaluate নোডে যাওয়া
builder.add_edge(START, "evaluate")

# ২. Conditional edge: route_by_marks-এর রিটার্ন অনুযায়ী পথ ভাগ করা
builder.add_conditional_edges(
    "evaluate",
    route_by_marks,
    {
        "pass_branch": "pass_msg",
        "fail_branch": "fail_msg",
    },
)

# উভয় শাখা শেষে END-এ গিয়ে গ্রাফ শেষ হবে
builder.add_edge("pass_msg", END)
builder.add_edge("fail_msg", END)

graph = builder.compile()

print(graph.invoke({"name": "Sakin", "marks": 78, "result": ""})["result"])
print(graph.invoke({"name": "Sakin", "marks": 32, "result": ""})["result"])
