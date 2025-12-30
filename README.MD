URL Shortener — Requirements Breakdown
Problem Statement (What are we building?)
1) We want a system that:
2) Takes a long URL
3) Generates a short URL
4) When someone opens the short URL → redirects to the original long URL

Example:
Input:  https://example.com/blog/how-to-scale-backend
Output: https://example.com/aB9xQ2


system design :
1) you will get the long url -> pass it a localhost short url -> if user click on that it should go to the long url 
    -> teck stack
        -> fiber 
        -> postgresql
    -> till here simple 

    