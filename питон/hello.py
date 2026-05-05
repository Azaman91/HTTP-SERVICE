
s = 0
max_num = 0
nums = [1, 2, 3, 4, 5, 6]
    
for n in nums:
    if n > max_num:
        max_num = n
    
for n in nums:
    if n == max_num:
        s += 1
    
print(s)




