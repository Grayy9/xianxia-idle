"""Seven husbandry sites with non-destructive material collection."""
import math

PASTURES = [
    ('山门灵苑', '青角灵鹿', '绵云羊', '竹林灵鸡', '绵云绒', '青壳灵卵'),
    ('青丘桑园', '云纹灵蚕', '青丘灵羊', '丹羽灵雉', '青丘绒', '丹羽灵卵'),
    ('赤霞兽苑', '赤角灵犀', '赤霞灵羊', '火冠灵鹑', '赤霞绒', '火冠灵卵'),
    ('星陨云圃', '玄翎灵鹤', '星纹灵羊', '星羽灵鹮', '星纹绒', '星羽灵卵'),
    ('月华灵境', '太阴灵貂', '月华灵羊', '月翎灵鸾', '月华绒', '月翎灵卵'),
    ('归元龙泽', '归元灵蛟', '归元灵羊', '碧羽灵鹏', '归元绒', '碧羽灵卵'),
    ('九霄仙苑', '九霄仙鹤', '云锦仙羊', '朱羽仙凰', '云锦仙绒', '朱羽仙卵'),
]


def extend_pastures(c, item, action, levels, secs, gx, es, ex, fees, fs, fx):
    c['pasture_sites'] = []
    lookup = {a['id']: a for a in c['actions']}
    for i, (level, row) in enumerate(zip(levels, PASTURES)):
        place, original, sheep, bird, fiber_name, egg_name = row
        zone = f'pasture_site_{level}'
        base, fiber, egg, cloth = [f'{kind}_{level}' for kind in ['beast', 'beast_fiber', 'beast_egg', 'beast_cloth']]
        c['pasture_sites'].append(dict(id=zone, name=place, level=level,
            description='照料灵兽收取自然产物：原有灵材、梳理绒毛与灵卵，分别供应既有配方、织造和灵膳。',
            animals=[dict(name=original, product=base), dict(name=sheep, product=fiber), dict(name=bird, product=egg)]))
        lookup[base]['zone'] = zone
        for id, name, animal, multiplier, branch, description in [
            (fiber, fiber_name, sheep, 1.1, 'fiber', '梳理灵羊所得绒毛，可纺织成绒布，制作法衣、轻甲与织梭。'),
            (egg, egg_name, bird, 1.25, 'egg', '照料灵禽所得灵卵，可与同档灵果烹制恢复气血的灵膳。'),
        ]:
            item(id, name, 'material', level, branch=branch, description=description)
            action('gather_' + id, '照料' + animal, 'beast', 'gather', level,
                   math.ceil(secs[i] * multiplier), math.ceil(gx[i] * multiplier),
                   out=id, mi=[3, 2, 2, 1, 1, 1, 1][i], ma=[6, 5, 4, 3, 2, 1, 1][i], zone=zone)
        item(cloth, fiber_name + '绒布', 'material', level, branch='cloth', description='以灵绒纺织的布料，用于法衣、轻甲与生活工具；高档纺织也需要低档灵丝线。')
        inputs = {fiber: 3}
        if level >= 10:
            inputs['thread'] = 1
        action('weave_' + cloth, '纺织' + fiber_name + '绒布', 'tailoring', 'craft', level,
               es[i], ex[i], inputs, cloth, 1, 2)
        for kind in ['light', 'robe']:
            out = f'armor_{kind}_{level}'
            herb = 'herb' if level == 1 else f'herb_{level}'
            action('pasture_' + out, '绒布制作' + c['items'][out]['name'], 'tailoring', 'craft', level,
                   math.ceil(es[i] * .6), ex[i], {cloth: 2, herb: 1}, out, cost=math.ceil(fees[i] * .5))
        out = f'food_{level}'
        action('pasture_' + out, '灵卵烹制' + c['items'][out]['name'], 'cooking', 'craft', level,
               fs[i], fx[i], {egg: 2, f'herb_fruit_{level}': 1}, out, 1, 3)
        out = f'tool_tailoring_{level}'
        action('pasture_' + out, '绒布制作' + c['items'][out]['name'], 'smithing', 'craft', level,
               math.ceil(es[i] * .6), ex[i], {cloth: 2, f'ore_{level}': 1, f'wood_{level}': 1}, out, cost=math.ceil(fees[i] * .5))
