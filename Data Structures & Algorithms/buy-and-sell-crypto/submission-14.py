class Solution:
    def maxProfit(self, prices: List[int]) -> int:
        b, mp = prices[0], 0

        for s in prices:
            mp = max(mp, s - b)
            b = min(s, b)
        
        return mp