"""Add deterministic, data-backed catalog descriptions before JSON export."""

SKILLS = {
    'herb': '采药', 'wood': '伐灵木', 'mining': '采矿', 'beast': '灵兽饲育',
    'alchemy': '炼丹', 'talisman': '制符', 'cooking': '灵膳', 'smithing': '炼器',
    'tailoring': '织造', 'point': '点化', 'enhance': '祭炼', 'meditate': '吐纳',
    'combat': '历练',
}
BRANCHES = {
    'sword': '剑修', 'saber': '刀修', 'spear': '枪修', 'bow': '弓修',
    'crossbow': '弩修', 'artifact': '御器', 'arcane': '术修', 'metal': '金行',
    'wood': '木行', 'water': '水行', 'fire': '火行', 'earth': '土行',
    'heavy': '重甲', 'light': '轻甲', 'robe': '法衣', 'hp': '气血',
    'attack': '物攻', 'magic': '术攻', 'herb': '采药', 'woodwork': '伐木',
    'mining': '采矿', 'beast': '饲育', 'alchemy': '炼丹', 'talisman': '制符',
    'cooking': '灵膳', 'smithing': '炼器', 'tailoring': '织造',
}
ELEMENTS = {'physical': '物理', 'arcane': '无相', 'metal': '金', 'wood': '木', 'water': '水', 'fire': '火', 'earth': '土'}
EFFECTS = {
    'shield20': '以造成伤害的一部分形成护盾', 'armor_break': '降低目标防御',
    'pierce_20': '攻击时削弱目标防御', 'pierce_30': '攻击时显著削弱目标防御',
    'mist': '施加失神，降低目标闪避', 'burn': '施加灼烧持续伤害',
    'poison': '施加中毒持续伤害', 'drain': '扰乱目标灵力', 'shield': '为自身形成护盾',
    'heal': '恢复自身气血', 'restoremp': '恢复自身灵力', 'accuracy_4': '提升命中',
    'evasion_4': '提升闪避', 'defense_8': '提升防御', 'mp_40': '增加灵力上限',
    'restore_mp': '战斗开始时恢复灵力', 'restore_mp_ratio': '在战斗中恢复灵力',
    'defense_down': '降低目标防御', 'accuracy_down': '降低目标命中',
    'fire': '造成火属性攻击', 'regeneration': '提供战斗中的气血恢复',
    'shield_mp': '形成护盾并恢复灵力', 'tea_xp': '增加生产经验',
    'tea_speed': '缩短生产周期', 'tea_yield': '增加生产产出',
}


def _limited(names, limit=3):
    unique = list(dict.fromkeys(names))
    return '、'.join(unique[:limit]) if unique else ''


def _index(catalog):
    sources, uses = {}, {}
    for action in catalog['actions']:
        for key in ('output', 'bonus_item'):
            item = action.get(key)
            if item:
                sources.setdefault(item, []).append(action)
        for item in action.get('random_outputs', []):
            sources.setdefault(item, []).append(action)
        for item in action.get('inputs', {}):
            uses.setdefault(item, []).append(action)
    for monster in catalog['monsters'].values():
        for drop in monster.get('drops', []):
            sources.setdefault(drop['item'], []).append({'name': f"{monster['name']}掉落", 'skill': 'combat', 'kind': 'drop'})
    return sources, uses


def _item_description(item_id, item, sources, uses, techniques):
    level = item.get('level', 1)
    kind = item.get('kind', '')
    source_names = _limited([f"{SKILLS.get(a.get('skill'), '修行')}·{a['name']}" for a in sources.get(item_id, [])])
    use_names = _limited([a['name'] for a in uses.get(item_id, []) if a.get('name')])
    if kind == 'book':
        technique = techniques.get(item_id.removeprefix('book_'), {})
        path = f"对应{technique.get('name', item['name'].removesuffix('秘籍'))}，供学习该门功法"
        return f"{item['name']}记载{technique.get('name', '修行法门')}。{path}；来源：{source_names or '尚无目录来源'}。"
    if kind == 'weapon':
        discipline = BRANCHES.get(item.get('branch'), item.get('branch', '通用'))
        stats = [f"物攻 {item['attack']}" for _ in [0] if item.get('attack')]
        stats += [f"术攻 {item['magic']}" for _ in [0] if item.get('magic')]
        stat_text = '，'.join(stats) or '基础武器'
        return f"{item['name']}为{discipline}武器，档位{level}；模板属性{stat_text}。制作：{source_names or '无直接配方'}。"
    if kind == 'armor':
        form = BRANCHES.get(item.get('branch'), '衣甲')
        attrs = [f"防御 {item['defense']}" for _ in [0] if item.get('defense')]
        attrs += [f"气血 {item['hp']}" for _ in [0] if item.get('hp')]
        attrs += [f"物攻 {item['attack']}" for _ in [0] if item.get('attack')]
        attrs += [f"术攻 {item['magic']}" for _ in [0] if item.get('magic')]
        return f"{item['name']}是{form}，档位{level}；模板属性{'、'.join(attrs) or '以基础防护为主'}。来源：{source_names or '无直接配方'}。"
    if kind == 'tool':
        skill = SKILLS.get(item.get('branch'), '生活技艺')
        return f"{item['name']}用于{skill}，档位{level}，模板行动速度加成{item.get('speed', 0)*100:g}%。制作来源：{source_names or '无直接配方'}。"
    if kind == 'charm':
        attrs = [f"气血 {item['hp']}" for _ in [0] if item.get('hp')]
        attrs += [f"物攻 {item['attack']}" for _ in [0] if item.get('attack')]
        attrs += [f"术攻 {item['magic']}" for _ in [0] if item.get('magic')]
        return f"{item['name']}是档位{level}的佩饰，模板属性{'、'.join(attrs) or '见装备详情'}。来源：{source_names or '无直接配方'}。"
    if kind == 'essence':
        return f"{item['name']}由点化凝成，保留对应草木灵性；档位{level}，用于祭炼等已列配方。来源：{source_names or '无直接来源'}。"
    if kind in ('herb', 'material'):
        use_text = f"主要用于{use_names}" if use_names else '当前目录未列出配方用途'
        source_text = f"来源为{source_names}" if source_names else '当前目录未配置获取来源'
        forms = {
            'herb': f"{item['name']}是档位{level}的灵植原材，{source_text}；{use_text}。",
            'ore': f"{item['name']}是档位{level}矿脉采得的矿材，{source_text}；{use_text}。",
            'wood': f"{item['name']}是档位{level}灵木原材，{source_text}；{use_text}。",
            'beast': f"{item['name']}是档位{level}灵兽产物，{source_text}；{use_text}。",
            'essence': f"{item['name']}是点化所得的档位{level}精华，{source_text}；{use_text}。",
        }
        prefix = item_id.split('_', 1)[0]
        form = forms.get(prefix)
        if item_id in ('fur', 'soul', 'core'):
            form = f"{item['name']}为兽类修行材料，{source_text}；{use_text}。"
        if item.get('branch') == 'ingot':
            form = f"{item['name']}是冶炼矿材所得的灵锭，档位{level}；{source_text}；{use_text}。"
        elif item.get('branch') in ('crystal', 'gem'):
            form = f"{item['name']}是加工矿脉晶材所得，档位{level}；{source_text}；{use_text}。"
        elif item.get('branch') == 'resin':
            form = f"{item['name']}由灵木提取，档位{level}；{source_text}；{use_text}。"
        elif item.get('branch') == 'board':
            form = f"{item['name']}是灵木加工的板材，档位{level}；{source_text}；{use_text}。"
        elif item.get('branch') == 'fiber':
            form = f"{item['name']}由灵兽梳理取得，档位{level}；{source_text}；{use_text}。"
        elif item.get('branch') == 'egg':
            form = f"{item['name']}是灵禽自然产下的灵卵，档位{level}；{source_text}；{use_text}。"
        elif item.get('branch') == 'cloth':
            form = f"{item['name']}由灵绒织成，档位{level}；{source_text}；{use_text}。"
        elif item_id in ('paper', 'thread', 'blank', 'catalyst'):
            purpose = {'paper': '尚未绘符的符纸', 'thread': '织造所需的灵丝线', 'blank': '炼器所需的粗器胚', 'catalyst': '炼丹所需的草木药引'}[item_id]
            form = f"{item['name']}是{purpose}，档位{level}；{source_text}；{use_text}。"
        return form or f"{item['name']}是档位{level}的修行原材，{source_text}；{use_text}。"
    if kind in ('tea', 'food', 'potion', 'pill', 'talisman'):
        kind_name = {'tea': '茶饮', 'food': '灵膳', 'potion': '回灵露', 'pill': '丹药', 'talisman': '符箓'}[kind]
        effect = EFFECTS.get(item.get('effect'), '用于对应补给配置')
        charges = item.get('charges', 0)
        details = f"持续{charges}{'场战斗' if kind == 'food' else '轮生产'}" if charges else ''
        if kind == 'pill' and item.get('cultivation'):
            effect = f"服用增加{item['cultivation']}修为"
        elif kind == 'food':
            details += f"，气血上限增加{item.get('hp', 0)}，每回合恢复气血{item.get('power', 0)*100:g}%"
        elif kind == 'potion':
            details = f"灵力不高于30%时自动使用，每场一次，恢复最大灵力的{item.get('power', 0)*100:g}%"
        elif kind == 'tea' and item.get('power'):
            details += f"，效果强度{item['power']*100:g}%"
        return f"{item['name']}是档位{level}的{kind_name}，{effect}{('，'+details) if details else ''}。来源：{source_names or '无直接配方'}。"
    if kind == 'cosmetic':
        return f"{item['name']}为装饰类制品，不参与装备属性；来源：{source_names or '无直接配方'}。"
    return f"{item['name']}是档位{level}的{kind or '修行'}物品。来源：{source_names or '当前目录未记录'}。"


def _monster_description(monster):
    weak = [ELEMENTS.get(element, element) for element, resist in monster.get('resists', {}).items() if resist < 0]
    attacks = f"常用招式为{monster.get('auto_name', '普通攻击')}与{monster.get('skill_name', '特殊招式')}"
    affinity = f"；对{'、'.join(sorted(weak))}属性较弱" if weak else '；目录未记录负抗性'
    boss = '本区首领，' if monster.get('boss') else ''
    return f"{boss}{monster['name']}盘踞于历练区域，{attacks}{affinity}。招式与抗性均以此处战斗图鉴为准。"


def _technique_description(technique):
    school = BRANCHES.get(technique.get('branch'), '通用')
    element = ELEMENTS.get(technique.get('element'), technique.get('element', '无相'))
    effect = EFFECTS.get(technique.get('effect'), '以对应招式参与自动战斗')
    if technique.get('effect') == 'restore_mp':
        effect = '命中时按造成伤害恢复自身灵力'
    if technique.get('passive'):
        requirement = {'spirit': '神识', 'body': '体魄', 'guard': '护体'}.get(technique.get('requirement'), '对应属性')
        return f"{technique['name']}是通用被动功法；效果为{effect}。学习要求{requirement}达到{technique.get('level', 1)}级。"
    return f"{technique['name']}是{school}{element}主动功法；消耗{technique.get('mp', 0)}灵力，冷却{technique.get('cooldown', 0)}回合，招式倍率{technique.get('power', 0):g}。{effect}。"


def annotate_catalog(catalog):
    """Fill only missing prose, deriving it from the actual data graph."""
    sources, uses = _index(catalog)
    for item_id, item in catalog['items'].items():
        if not item.get('description', '').strip():
            item['description'] = _item_description(item_id, item, sources, uses, catalog['techniques'])
    for monster in catalog['monsters'].values():
        if not monster.get('description', '').strip():
            monster['description'] = _monster_description(monster)
    for technique in catalog['techniques'].values():
        if not technique.get('description', '').strip():
            technique['description'] = _technique_description(technique)
