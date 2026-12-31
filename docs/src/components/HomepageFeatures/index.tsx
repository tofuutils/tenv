import type {ReactNode} from 'react';
import clsx from 'clsx';
import Heading from '@theme/Heading';
import styles from './styles.module.css';

const features = [
  {
    title: 'Versatile Version Management',
    description: 'Easily switch between different versions of OpenTofu, Terraform, Terragrunt, Terramate and Atmos.',
  },
  {
    title: 'Semver 2.0.0 Compatibility',
    description: 'Uses go-version for semantic versioning and HCL parser to extract required version constraints.',
  },
  {
    title: 'Signature Verification',
    description: 'Supports cosign and PGP signature verification for secure downloads.',
  },
];

type FeatureItem = {
  title: string;
  Svg: React.ComponentType<React.ComponentProps<'svg'>>;
  description: ReactNode;
};

const FeatureList: FeatureItem[] = [
  {
    title: features[0].title,
    Svg: require('@site/static/img/undraw_docusaurus_mountain.svg').default,
    description: <>{features[0].description}</>,
  },
  {
    title: features[1].title,
    Svg: require('@site/static/img/undraw_docusaurus_tree.svg').default,
    description: <>{features[1].description}</>,
  },
  {
    title: features[2].title,
    Svg: require('@site/static/img/undraw_docusaurus_react.svg').default,
    description: <>{features[2].description}</>,
  },
];

function Feature({title, Svg, description}: FeatureItem) {
  return (
    <div className={clsx('col col--4')} style={{display: 'flex', flexDirection: 'column', alignItems: 'center'}}>
      <div className="text--center">
        <Svg className={styles.featureSvg} role="img" />
      </div>
      <div className="text--center padding-horiz--md">
        <Heading as="h3">{title}</Heading>
        <p>{description}</p>
      </div>
    </div>
  );
}

export default function HomepageFeatures(): ReactNode {
  return (
    <section className={styles.features}>
      <div className="container">
        <div className="row">
          {FeatureList.map((props, idx) => (
            <Feature key={idx} {...props} />
          ))}
        </div>
      </div>
    </section>
  );
}