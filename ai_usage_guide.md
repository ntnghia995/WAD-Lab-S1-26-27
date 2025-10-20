# AI Usage Guide for Web Development & Net-Centric Labs

## Introduction

This guide outlines how to use AI tools effectively and responsibly in your lab work. AI can be a powerful learning companion when used correctly, but it can also hinder your learning if misused. This guide will help you maximize your learning while leveraging AI assistance.

## Core Philosophy: AI as a Learning Partner, Not a Replacement

The goal of using AI in this course is to **enhance your understanding**, not to bypass the learning process. Think of AI as a tutor or pair programming partner, not as someone to do your homework for you.

## ✅ Appropriate Uses of AI

### 1. Understanding Concepts
- **Ask for explanations** of technical concepts you don't understand
- **Request examples** to illustrate how something works
- **Compare different approaches** to solving a problem
- **Get clarification** on error messages or documentation

**Example:** "Can you explain how async/await works in JavaScript compared to promises?"

### 2. Debugging Assistance
- **Paste error messages** and ask for possible causes
- **Request help understanding** why your code isn't working
- **Ask for debugging strategies** for specific issues
- **Important:** Always try to understand the bug yourself first

**Example:** "I'm getting a 'Cannot read property of undefined' error on line 23. Here's my code [paste code]. What might be causing this?"

### 3. Code Review and Improvement
- **Ask for feedback** on code you've written
- **Request suggestions** for better practices
- **Learn about optimization** techniques
- **Understand security implications** of your code

**Example:** "I wrote this function to handle user authentication. Can you review it for security issues and best practices?"

### 4. Learning New Technologies
- **Get an overview** of a new framework or library
- **Ask for step-by-step tutorials** on specific features
- **Understand project structure** and architecture patterns
- **Learn about best practices** in the ecosystem

**Example:** "I need to learn Express.js for our next lab. Can you give me an overview of its core concepts and a simple example?"

### 5. Planning and Architecture
- **Discuss different approaches** before coding
- **Ask about pros and cons** of design decisions
- **Get help structuring** your project
- **Understand design patterns** relevant to your task

**Example:** "I need to build a real-time chat application. What architecture would you recommend and why?"

## ❌ Inappropriate Uses of AI

### 1. Direct Solution Generation
- ❌ "Write the complete code for Lab 3"
- ❌ "Give me the answer to assignment question 5"
- ❌ Copying entire solutions without understanding them

### 2. Bypassing the Learning Process
- ❌ Using AI to complete assignments without attempting them first
- ❌ Not reading the lab materials or documentation
- ❌ Relying on AI instead of debugging yourself

### 3. Submitting AI-Generated Code as Your Own
- ❌ Copying and pasting AI code without modification or understanding
- ❌ Not being able to explain your submitted code
- ❌ Using AI-generated comments without verifying accuracy

## The 80/20 Rule for AI Usage

**You should write at least 80% of your code yourself.**

AI should assist with:
- The remaining 20% where you're stuck
- Understanding concepts
- Reviewing and improving your work
- Learning new patterns or techniques

If you find yourself relying on AI for more than 20% of your code, you're likely not learning effectively.

## Best Practices for Effective AI Usage

### 1. Always Attempt First
Before asking AI for help:
1. Read the lab instructions carefully
2. Review relevant documentation
3. Try to solve the problem yourself
4. Write pseudocode or outline your approach
5. Only then, ask AI for specific guidance

### 2. Ask Specific Questions
**Bad:** "How do I do this lab?"

**Good:** "I'm trying to implement user authentication using JWT tokens. I understand the concept, but I'm not sure how to verify the token on the server side. Can you explain the verification process?"

### 3. Understand Before Implementing
When AI provides code:
1. Read through it line by line
2. Look up any functions or methods you don't recognize
3. Modify it to fit your specific needs
4. Add comments in your own words
5. Test it to ensure you understand how it works

### 4. Iterate and Learn
- Start with simple questions
- Build on what you learn
- Ask follow-up questions to deepen understanding
- Apply the concepts to slightly different problems

### 5. Document Your Learning Process
In your lab reports or comments, you may include:
- What you tried before asking AI
- What specific help you requested
- What you learned from the AI interaction
- How you modified or improved the AI's suggestions

## Common Scenarios and How to Handle Them

### Scenario 1: You're Completely Stuck
**Wrong approach:** "Give me the solution to this problem"

**Right approach:**
1. Explain what you're trying to accomplish
2. Show what you've tried so far
3. Ask for hints or direction, not complete solutions
4. Request explanation of concepts, not just code

**Example conversation:**

**You:** "I'm working on Lab 4 where I need to create a REST API endpoint that handles file uploads. I've read the documentation on multer middleware, but I'm stuck on how to integrate it with my existing Express routes. Here's what I have so far: [shows router setup]. I understand that multer processes the multipart form data, but I'm not sure where to configure the storage destination and how to access the uploaded file in my route handler. Can you explain the flow?"

**AI:** [Explains multer configuration and flow]

**You:** "Okay, so I need to configure multer before using it as middleware. Let me try setting up the storage configuration. Should I do this in the same file as my routes or in a separate config file?"

**AI:** [Provides guidance on project organization]

**You:** "Got it, I'll create a separate config file for better organization. Let me implement this and test it."

### Scenario 2: Your Code Has Bugs
**Wrong approach:** Paste all your code and ask AI to fix it

**Right approach:**
1. Try to isolate the bug yourself
2. Use console.log or debugger to understand the flow
3. Ask AI about specific error messages or unexpected behavior
4. Request debugging strategies, not just fixes

**Example conversation:**

**You:** "I'm getting an unexpected behavior in my React app. When a user clicks the 'Delete' button, it should remove the item from the list, but instead it's deleting the wrong item. I've added console.logs and noticed that the item ID being passed is correct, but the wrong item gets removed. Here's my delete handler: [shows code]. The console shows id: 5, but item 3 gets deleted instead. What debugging approach should I take?"

**AI:** [Suggests checking key props and state updates]

**You:** "Ah! I think I see it - I'm using the array index as the key instead of the unique ID. Let me check my map function... Yes, that's the issue. So when I delete an item, React is reconciling based on index position, not the actual item identity?"

**AI:** [Confirms and explains React reconciliation]

**You:** "That makes sense. I'll change the key to use the unique ID field. This also explains why I've been having weird issues with my form inputs. Thanks for the debugging direction!"

### Scenario 3: Learning a New Framework
**Wrong approach:** Ask AI to build your entire project

**Right approach:**
1. Ask for an overview and key concepts
2. Request simple, focused examples
3. Try implementing basic features yourself
4. Ask for clarification on specific features or patterns

**Example conversation:**

**You:** "We're starting to work with Vue.js in our next lab. I'm familiar with vanilla JavaScript but haven't used any frameworks before. Can you give me an overview of Vue's core concepts and how it differs from writing regular JavaScript?"

**AI:** [Explains Vue basics: reactivity, components, directives, etc.]

**You:** "Thanks! The reactivity concept is interesting. So if I understand correctly, when I change a data property, Vue automatically updates the DOM? Can you show me a simple example of a counter that increments when you click a button?"

**AI:** [Provides simple counter example]

**You:** "Okay, I see the pattern. Let me try creating a simple todo list component myself using this same pattern. I'll work on it and come back if I get stuck."

[Later:]

**You:** "I created the todo list and it mostly works, but I'm confused about why my computed property isn't updating. Here's my code: [shows code]. I thought computed properties automatically recalculate when their dependencies change?"

**AI:** [Identifies the issue and explains computed properties]

**You:** "Ah, I was mutating the array directly with push(). I need to use methods that trigger reactivity. Let me refactor this."

### Scenario 4: Optimizing Your Code
**Wrong approach:** Ask AI to rewrite your code to be "better"

**Right approach:**
1. Ask for a review of specific aspects (performance, security, readability)
2. Request explanations of why certain approaches are better
3. Implement improvements yourself based on suggestions
4. Ask follow-up questions about trade-offs

### Scenario 5: Working on a Course Project
**Wrong approach:** "Build me an e-commerce website with user authentication, product catalog, and shopping cart"

**Right approach:**
1. Break the project into smaller components
2. Plan the architecture yourself first
3. Ask for guidance on specific technical decisions
4. Implement each feature incrementally with understanding

**Example conversation:**

**You:** "I'm building an e-commerce project for class. I've planned to use Node.js/Express for the backend and React for frontend. I need to implement a shopping cart. I'm thinking of two approaches: storing cart data in localStorage on the client side, or storing it in the database on the server side. What are the pros and cons of each approach?"

**AI:** [Explains trade-offs of each approach]

**You:** "Thanks! Based on that, I'll use localStorage for guest users and sync to the database for logged-in users. Now, I'm trying to figure out the data structure for the cart. Should I store it as an array of product IDs or as objects with product details and quantities?"

**AI:** [Provides guidance on data structure]

**You:** "That makes sense. Let me implement the basic cart functionality with that structure. I'll come back if I run into specific issues."

[Later, after implementing:]

**You:** "I've implemented the add-to-cart functionality: [shows your code]. It works, but I'm concerned about race conditions if a user clicks 'add to cart' multiple times quickly. How should I handle this?"

**AI:** [Suggests debouncing or optimistic UI patterns]

**You:** "Great! I'll implement debouncing. Can you explain how debouncing works conceptually so I can write it myself?"

## Red Flags: Signs You're Misusing AI

- You can't explain how your code works
- You're spending more time prompting AI than coding
- You didn't attempt the problem before asking AI
- You're copying large blocks of code without modification
- You're asking AI to complete entire assignments
- You feel anxious about coding without AI available

## Assessment and Academic Integrity

### What Your Instructor Will Evaluate
- Your **understanding** of the code, not just whether it works
- Your ability to **explain and defend** your implementation choices
- Your **problem-solving process**, not just the final solution
- Whether you can **modify and extend** your code

### You May Be Asked To:
- Explain your code line by line
- Modify your implementation on the spot
- Debug issues in your code without AI assistance
- Answer questions about alternatives and trade-offs

### Academic Honesty
Using AI is permitted, but:
- You must **understand** everything you submit
- You should be able to **recreate** your solution without AI
- You must **cite** when AI significantly contributed to your solution
- Submitting code you don't understand is still academic dishonesty

## Suggested Workflow for Labs

1. **Read and Plan (No AI)**
   - Read the entire lab assignment
   - Understand the requirements
   - Plan your approach

2. **Initial Implementation (Minimal AI)**
   - Write the basic structure yourself
   - Implement what you know
   - Take notes on what you don't understand

3. **Learning Phase (Strategic AI Use)**
   - Ask AI about specific concepts you're struggling with
   - Request explanations, not solutions
   - Experiment with what you learn

4. **Implementation (Your Code)**
   - Write your implementation based on understanding
   - Use AI for debugging and clarification only
   - Make sure you can explain every line

5. **Review and Improve (AI as Reviewer)**
   - Ask AI to review your completed code
   - Learn from suggestions
   - Implement improvements yourself

6. **Testing and Debugging (Minimal AI)**
   - Test thoroughly yourself
   - Debug issues independently when possible
   - Use AI only for stubborn bugs you can't solve

## Tips for Better AI Interactions

1. **Be conversational** - Explain your thought process
2. **Provide context** - Share what you know and what you've tried
3. **Ask for explanations** - Don't just accept code, understand it
4. **Challenge the AI** - Ask "why" and "what if"
5. **Verify everything** - AI can make mistakes, always test and verify

## Example Good AI Conversations

### Example 1: Concept Learning
**You:** "I'm learning about RESTful APIs. I understand that GET requests retrieve data, but I'm confused about when to use PUT vs PATCH for updates. Can you explain the difference with examples?"

**AI:** [Provides explanation]

**You:** "Thanks! So if I want to update just the email field of a user profile, PATCH would be more appropriate than PUT?"

**AI:** [Confirms and elaborates]

**You:** "Got it. Let me try implementing this in my code..."

### Example 2: Debugging Help
**You:** "I'm getting a CORS error when trying to fetch data from my Express API to my React frontend. I've added the cors middleware like this: [code]. Both are running on localhost but different ports. What am I missing?"

**AI:** [Provides explanation and suggestions]

**You:** "I see, I need to specify the origin. Let me try that and see if it works."

### Example 3: Code Review
**You:** "I wrote this function to validate user input before saving to the database: [code]. Can you review it for security issues? I want to make sure I'm not vulnerable to SQL injection or XSS attacks."

**AI:** [Provides feedback]

**You:** "Thanks for pointing out the input sanitization issue. I'll research parameterized queries and implement that instead."

## Conclusion

AI is a powerful tool that can accelerate your learning when used correctly. The key is to maintain your role as the primary learner and problem-solver, using AI as a guide and resource rather than a shortcut.

Remember: The goal is not just to complete the labs, but to **become a competent web developer**. The skills you develop through genuine struggle and problem-solving will serve you far better than the ability to prompt AI effectively.

**When in doubt, ask yourself:** "Am I using AI to learn, or to avoid learning?"

---

*If you're ever unsure whether your use of AI is appropriate, please ask your instructor. We're here to help you learn effectively.*